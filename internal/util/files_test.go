package util

import (
	"fmt"
	"io/ioutil"
	"os"
	"testing"
)

func TestGetAudioInfoAndToMp3(t *testing.T) {
	audioFile := "/Users/zhangbo/Desktop/pcm-test/asr_audio_1.pcm"
	reader, err := readAudioFile(audioFile)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	audioInfo, audioData, err := GetAudioInfoAndToMp3(reader, "pcm")
	t.Log(audioInfo, audioData, err)
}

func readAudioFile(filePath string) ([]byte, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	audioData, err := ioutil.ReadAll(file)
	if err != nil {
		return nil, err
	}

	return audioData, nil
}
