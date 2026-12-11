package whisper

import (
	"math"
	"sync"
	"time"

	"github.com/mrlm-net/voice-goio/internal/dsp"
)

// Microphone calibration: a level meter, an input gain (fixed or automatic)
// and a report on each take, for a settings panel that says "speak now",
// "too loud" or "too quiet". All levels are dBFS: 0 is full scale, a
// 16 bit sample of ±32768.
const (
	// LevelFloor is the level of silence, of no audio and of a closed
	// microphone: finite, so a meter can draw it.
	LevelFloor = dsp.FloorDB
	// ClipDB is the peak at and above which a take counts as clipped.
	ClipDB = -1.0
	// QuietDB is the take RMS below which a take counts as too quiet.
	QuietDB = -50.0
	// MinGainDB and MaxGainDB bound SetGain.
	MinGainDB = -30.0
	MaxGainDB = 30.0
	// AutoGainTargetDB is the peak automatic gain brings each take to.
	AutoGainTargetDB = -3.0
	// AutoGainMaxDB is the most automatic gain boosts a take by; it
	// attenuates down to MinGainDB.
	AutoGainMaxDB = 24.0
	// levelStale is how old the last buffer may be before Level reports
	// LevelFloor (the device stopped delivering or was closed).
	levelStale = 500 * time.Millisecond
)

// Take describes the last recording a recorder wrote, from Stop.
type Take struct {
	// PeakDB and RMSDB are the recording as captured, before gain.
	PeakDB, RMSDB float64
	// GainDB is the gain applied: SetGain's, or with AutoGain the one
	// chosen for this take.
	GainDB float64
	// OutPeakDB and OutRMSDB are what went into the WAV, after gain and
	// the limiter.
	OutPeakDB, OutRMSDB float64
	// Clipped: the captured peak, or the peak after gain before the
	// limiter, reached ClipDB, or a sample was at full scale. "Too loud":
	// turn the gain or the microphone down.
	Clipped bool
	// TooQuiet: OutRMSDB is below QuietDB. "Too quiet": turn the gain up
	// or move the microphone closer.
	TooQuiet bool
	// Duration of the recording, pre-roll included.
	Duration time.Duration
}

// Calibrator is a recorder with a level meter, an input gain and a report
// on its last take (WaveInRecorder, on Windows). Its methods are safe for
// concurrent use, also while recording.
type Calibrator interface {
	// Level is the peak and RMS of the last ~100 ms captured, before gain;
	// LevelFloor when the microphone is closed or delivers nothing. It is
	// live while recording and while the microphone is kept open between
	// recordings (Warm).
	Level() (peakDB, rmsDB float64)
	// SetGain sets the gain applied to each take, in dB, clamped to
	// MinGainDB..MaxGainDB; 0 (the default) leaves the audio untouched.
	SetGain(db float64)
	// Gain is SetGain's value.
	Gain() float64
	// SetAutoGain on brings each take's peak to AutoGainTargetDB, boosting
	// by at most AutoGainMaxDB, instead of SetGain's fixed gain.
	SetAutoGain(on bool)
	// AutoGain is SetAutoGain's value; off by default.
	AutoGain() bool
	// LastTake reports the last take Stop wrote; false before the first.
	LastTake() (Take, bool)
}

// Calibrator returns the recorder's Calibrator, when it has one.
func (r *Recognizer) Calibrator() (Calibrator, bool) {
	c, ok := r.opt.Recorder.(Calibrator)
	return c, ok
}

// calibration is a recorder's meter, gain and last take.
type calibration struct {
	mu       sync.Mutex
	gain     float64
	auto     bool
	take     Take
	hasTake  bool
	peak     float64
	rms      float64
	measured time.Time
}

func (c *calibration) setGain(db float64) {
	if math.IsNaN(db) {
		db = 0
	}
	c.mu.Lock()
	c.gain = min(MaxGainDB, max(MinGainDB, db))
	c.mu.Unlock()
}

func (c *calibration) getGain() float64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.gain
}

func (c *calibration) setAuto(on bool) {
	c.mu.Lock()
	c.auto = on
	c.mu.Unlock()
}

func (c *calibration) getAuto() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.auto
}

// measure records the level of a buffer just captured.
func (c *calibration) measure(pcm []int16, now time.Time) (peakDB, rmsDB float64) {
	peakDB, rmsDB = dsp.LevelsInt16(pcm)
	c.mu.Lock()
	c.peak, c.rms, c.measured = peakDB, rmsDB, now
	c.mu.Unlock()
	return peakDB, rmsDB
}

// level is the last buffer's, LevelFloor when there is none recent.
func (c *calibration) level(now time.Time) (peakDB, rmsDB float64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.measured.IsZero() || now.Sub(c.measured) > levelStale {
		return LevelFloor, LevelFloor
	}
	return c.peak, c.rms
}

// closed drops the meter to LevelFloor at once.
func (c *calibration) closed() {
	c.mu.Lock()
	c.measured = time.Time{}
	c.mu.Unlock()
}

// process applies the gain to a take and keeps its report.
func (c *calibration) process(pcm []int16, rate int) []int16 {
	c.mu.Lock()
	gain, auto := c.gain, c.auto
	c.mu.Unlock()
	out, t := processTake(pcm, rate, gain, auto)
	c.mu.Lock()
	c.take, c.hasTake = t, true
	c.mu.Unlock()
	return out
}

func (c *calibration) lastTake() (Take, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.take, c.hasTake
}

// autoGain is the gain bringing a peak to AutoGainTargetDB.
func autoGain(peakDB float64) float64 {
	if peakDB <= LevelFloor {
		return 0
	}
	return min(AutoGainMaxDB, max(MinGainDB, AutoGainTargetDB-peakDB))
}

// processTake applies gainDB (or with auto the automatic gain) to a take
// and describes it. A gain of 0 returns pcm itself. A gain that would take
// the peak past ClipDB goes through a soft limiter with its ceiling at
// ClipDB, so a sample is bent, never wrapped.
func processTake(pcm []int16, rate int, gainDB float64, auto bool) ([]int16, Take) {
	t := Take{GainDB: gainDB}
	if rate > 0 {
		t.Duration = time.Duration(len(pcm)) * time.Second / time.Duration(rate)
	}
	t.PeakDB, t.RMSDB = dsp.LevelsInt16(pcm)
	full := false
	for _, s := range pcm {
		if s == math.MaxInt16 || s == math.MinInt16 {
			full = true
			break
		}
	}
	if auto {
		t.GainDB = autoGain(t.PeakDB)
	}
	out := pcm
	prePeak := t.PeakDB
	if t.GainDB != 0 && len(pcm) > 0 {
		buf := dsp.FromInt16(pcm)
		dsp.Gain(buf, t.GainDB)
		prePeak = dsp.ToDB(dsp.Peak(buf))
		if prePeak > ClipDB {
			dsp.SoftLimit(buf, ClipDB)
		}
		out = dsp.ToInt16(buf)
	}
	t.OutPeakDB, t.OutRMSDB = dsp.LevelsInt16(out)
	t.Clipped = full || t.PeakDB >= ClipDB || prePeak >= ClipDB
	t.TooQuiet = t.OutRMSDB < QuietDB
	return out, t
}
