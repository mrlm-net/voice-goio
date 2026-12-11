package whisper

import (
	"math"
	"sync"
	"testing"
	"time"

	voicegoio "github.com/mrlm-net/voice-goio"
)

// tone is a 1 kHz sine at peak dBFS, 16 kHz.
func tone(peakDB float64, seconds float64) []int16 {
	a := 32768 * math.Pow(10, peakDB/20)
	out := make([]int16, int(16000*seconds))
	for i := range out {
		out[i] = int16(math.Round(a * math.Sin(2*math.Pi*1000*float64(i)/16000)))
	}
	return out
}

func near(a, b float64) bool { return math.Abs(a-b) < 0.1 }

func TestTakeNoGainUntouched(t *testing.T) {
	in := tone(-20, 0.5)
	out, tk := processTake(in, 16000, 0, false)
	if &out[0] != &in[0] {
		t.Error("gain 0 copied the take")
	}
	if !near(tk.PeakDB, -20) || !near(tk.RMSDB, -23.01) || tk.OutPeakDB != tk.PeakDB || tk.GainDB != 0 {
		t.Errorf("%+v", tk)
	}
	if tk.Clipped || tk.TooQuiet || tk.Duration != 500*time.Millisecond {
		t.Errorf("flags: %+v", tk)
	}
}

func TestTakeGain(t *testing.T) {
	_, tk := processTake(tone(-20, 0.5), 16000, 6, false)
	if !near(tk.OutPeakDB, -14) || !near(tk.OutRMSDB, -17.01) || tk.Clipped {
		t.Errorf("+6 dB: %+v", tk)
	}
}

// A gain past full scale is limited, never wrapped, and flagged.
func TestTakeGainLimited(t *testing.T) {
	in := tone(-6, 0.5)
	out, tk := processTake(in, 16000, 20, false)
	if !tk.Clipped {
		t.Error("not flagged clipped")
	}
	if tk.OutPeakDB > ClipDB+0.01 {
		t.Errorf("limited peak %.2f above %v", tk.OutPeakDB, ClipDB)
	}
	for i := range in {
		if (in[i] > 0 && out[i] < 0) || (in[i] < 0 && out[i] > 0) {
			t.Fatalf("sample %d wrapped: %d -> %d", i, in[i], out[i])
		}
	}
}

func TestTakeClippedInput(t *testing.T) {
	in := tone(-20, 0.1)
	in[10] = math.MaxInt16
	if _, tk := processTake(in, 16000, 0, false); !tk.Clipped {
		t.Error("full scale sample not flagged")
	}
	if _, tk := processTake(tone(-0.5, 0.1), 16000, 0, false); !tk.Clipped {
		t.Error("-0.5 dBFS peak not flagged")
	}
	if _, tk := processTake(tone(-2, 0.1), 16000, 0, false); tk.Clipped {
		t.Error("-2 dBFS peak flagged")
	}
}

func TestTakeQuiet(t *testing.T) {
	if _, tk := processTake(tone(-55, 0.5), 16000, 0, false); !tk.TooQuiet {
		t.Errorf("-58 dB RMS not too quiet: %+v", tk)
	}
	// Gain lifts it out of too quiet.
	if _, tk := processTake(tone(-55, 0.5), 16000, 20, false); tk.TooQuiet {
		t.Errorf("+20 dB still too quiet: %+v", tk)
	}
	if _, tk := processTake(make([]int16, 1600), 16000, 0, true); !tk.TooQuiet || tk.PeakDB != LevelFloor || tk.GainDB != 0 {
		t.Errorf("silence: %+v", tk)
	}
	if _, tk := processTake(nil, 16000, 6, false); !tk.TooQuiet || tk.OutPeakDB != LevelFloor {
		t.Errorf("empty: %+v", tk)
	}
}

func TestTakeAutoGain(t *testing.T) {
	for _, c := range []struct{ in, gain, out float64 }{
		{-20, 17, AutoGainTargetDB},               // boosted to the target
		{-1.5, -1.5, AutoGainTargetDB},            // a hot take is brought down
		{-40, AutoGainMaxDB, -40 + AutoGainMaxDB}, // the boost is capped
	} {
		_, tk := processTake(tone(c.in, 0.5), 16000, 9, true)
		if !near(tk.GainDB, c.gain) || !near(tk.OutPeakDB, c.out) {
			t.Errorf("auto on %v dBFS: gain %.2f out %.2f, want %v %v", c.in, tk.GainDB, tk.OutPeakDB, c.gain, c.out)
		}
	}
}

func TestCalibrationSettings(t *testing.T) {
	var c calibration
	if c.getGain() != 0 || c.getAuto() {
		t.Error("zero value not neutral")
	}
	c.setGain(100)
	if c.getGain() != MaxGainDB {
		t.Errorf("gain %v, want clamp %v", c.getGain(), MaxGainDB)
	}
	c.setGain(-100)
	if c.getGain() != MinGainDB {
		t.Errorf("gain %v, want clamp %v", c.getGain(), MinGainDB)
	}
	c.setGain(math.NaN())
	if c.getGain() != 0 {
		t.Error("NaN gain not 0")
	}
	if _, ok := c.lastTake(); ok {
		t.Error("a take before any")
	}
	c.setGain(6)
	c.process(tone(-20, 0.1), 16000)
	if tk, ok := c.lastTake(); !ok || !near(tk.OutPeakDB, -14) {
		t.Errorf("last take %+v %v", tk, ok)
	}
}

func TestCalibrationLevel(t *testing.T) {
	var c calibration
	now := time.Now()
	if p, r := c.level(now); p != LevelFloor || r != LevelFloor {
		t.Errorf("no audio: %v %v", p, r)
	}
	c.measure(tone(-12, 0.1), now)
	if p, r := c.level(now.Add(100 * time.Millisecond)); !near(p, -12) || !near(r, -15.01) {
		t.Errorf("level %v %v", p, r)
	}
	if p, _ := c.level(now.Add(time.Second)); p != LevelFloor {
		t.Errorf("stale level %v", p)
	}
	c.measure(tone(-12, 0.1), now)
	c.closed()
	if p, _ := c.level(now); p != LevelFloor {
		t.Errorf("closed level %v", p)
	}
}

// The meter, the gain and takes from several goroutines (go test -race).
func TestCalibrationConcurrent(t *testing.T) {
	var c calibration
	var wg sync.WaitGroup
	for i := range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range 50 {
				c.setGain(float64(j % 10))
				c.setAuto(i%2 == 0)
				c.measure(tone(-20, 0.01), time.Now())
				c.level(time.Now())
				c.process(tone(-20, 0.01), 16000)
				c.lastTake()
			}
		}()
	}
	wg.Wait()
}

// Strictness changes after New, also while results are being tagged.
func TestSetMinConfidence(t *testing.T) {
	r := newRec(t, true)
	if r.MinConfidence() != 0.5 {
		t.Errorf("default %v", r.MinConfidence())
	}
	wav := said(t, "Speedbird 123, cross runway 12.")
	if got := r.RecognizeFile(wav); got.Tags["intent"] != "cross" {
		t.Fatalf("%v", got.Tags)
	}
	r.SetMinConfidence(1.5)
	got := r.RecognizeFile(wav)
	if got.Tags["intent"] != voicegoio.IntentSayAgain || got.Tags[voicegoio.TagReason] != voicegoio.ReasonLowConfidence {
		t.Errorf("strict: %v", got.Tags)
	}
	r.SetMinConfidence(0)
	if r.MinConfidence() != 0.5 {
		t.Errorf("reset %v", r.MinConfidence())
	}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := range 100 {
			r.SetMinConfidence(float32(i%10) / 10)
		}
	}()
	go func() {
		defer wg.Done()
		r.RecognizeFile(wav)
	}()
	wg.Wait()
}

func TestCalibratorOf(t *testing.T) {
	r := newRec(t, true)
	r.opt.Recorder = &fileRecorder{}
	if _, ok := r.Calibrator(); ok {
		t.Error("fileRecorder is no Calibrator")
	}
}
