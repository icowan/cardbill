package util

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"github.com/pkg/errors"
	ffmpeg_go "github.com/u2takey/ffmpeg-go"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

var fileTypeMap sync.Map

func init() {
	fileTypeMap.Store("ffd8ffe000104a464946", "jpg")  //JPEG (jpg)
	fileTypeMap.Store("89504e470d0a1a0a0000", "png")  //PNG (png)
	fileTypeMap.Store("47494638396126026f01", "gif")  //GIF (gif)
	fileTypeMap.Store("49492a00227105008037", "tif")  //TIFF (tif)
	fileTypeMap.Store("424d228c010000000000", "bmp")  //16色位图(bmp)
	fileTypeMap.Store("424d8240090000000000", "bmp")  //24位位图(bmp)
	fileTypeMap.Store("424d8e1b030000000000", "bmp")  //256色位图(bmp)
	fileTypeMap.Store("41433130313500000000", "dwg")  //CAD (dwg)
	fileTypeMap.Store("3c21444f435459504520", "html") //HTML (html)   3c68746d6c3e0  3c68746d6c3e0
	fileTypeMap.Store("3c68746d6c3e0", "html")        //HTML (html)   3c68746d6c3e0  3c68746d6c3e0
	fileTypeMap.Store("3c21646f637479706520", "htm")  //HTM (htm)
	fileTypeMap.Store("48544d4c207b0d0a0942", "css")  //css
	fileTypeMap.Store("696b2e71623d696b2e71", "js")   //js
	fileTypeMap.Store("7b5c727466315c616e73", "rtf")  //Rich Text Format (rtf)
	fileTypeMap.Store("38425053000100000000", "psd")  //Photoshop (psd)
	fileTypeMap.Store("46726f6d3a203d3f6762", "eml")  //Email [Outlook Express 6] (eml)
	fileTypeMap.Store("d0cf11e0a1b11ae10000", "doc")  //MS Excel 注意：word、msi 和 excel的文件头一样
	fileTypeMap.Store("d0cf11e0a1b11ae10000", "vsd")  //Visio 绘图
	fileTypeMap.Store("5374616E64617264204A", "mdb")  //MS Access (mdb)
	fileTypeMap.Store("252150532D41646F6265", "ps")
	fileTypeMap.Store("255044462d312e350d0a", "pdf")  //Adobe Acrobat (pdf)
	fileTypeMap.Store("2e524d46000000120001", "rmvb") //rmvb/rm相同
	fileTypeMap.Store("464c5601050000000900", "flv")  //flv与f4v相同
	fileTypeMap.Store("00000020667479706d70", "mp4")
	fileTypeMap.Store("49443303000000002176", "mp3")
	fileTypeMap.Store("000001ba210001000180", "mpg") //
	fileTypeMap.Store("3026b2758e66cf11a6d9", "wmv") //wmv与asf相同
	fileTypeMap.Store("52494646e27807005741", "wav") //Wave (wav)
	fileTypeMap.Store("52494646d07d60074156", "avi")
	fileTypeMap.Store("4d546864000000060001", "mid") //MIDI (mid)
	fileTypeMap.Store("504b0304140000000800", "zip")
	fileTypeMap.Store("526172211a0700cf9073", "rar")
	fileTypeMap.Store("235468697320636f6e66", "ini")
	fileTypeMap.Store("504b03040a0000000000", "jar")
	fileTypeMap.Store("4d5a9000030000000400", "exe")        //可执行文件
	fileTypeMap.Store("3c25402070616765206c", "jsp")        //jsp文件
	fileTypeMap.Store("4d616e69666573742d56", "mf")         //MF文件
	fileTypeMap.Store("3c3f786d6c2076657273", "xml")        //xml文件
	fileTypeMap.Store("494e5345525420494e54", "sql")        //xml文件
	fileTypeMap.Store("7061636b616765207765", "java")       //java文件
	fileTypeMap.Store("406563686f206f66660d", "bat")        //bat文件
	fileTypeMap.Store("1f8b0800000000000000", "gz")         //gz文件
	fileTypeMap.Store("6c6f67346a2e726f6f74", "properties") //bat文件
	fileTypeMap.Store("cafebabe0000002e0041", "class")      //bat文件
	fileTypeMap.Store("49545346030000006000", "chm")        //bat文件
	fileTypeMap.Store("04000000010000001300", "mxp")        //bat文件
	fileTypeMap.Store("504b0304140006000800", "docx")       //docx文件
	fileTypeMap.Store("d0cf11e0a1b11ae10000", "wps")        //WPS文字wps、表格et、演示dps都是一样的
	fileTypeMap.Store("6431303a637265617465", "torrent")
	fileTypeMap.Store("6D6F6F76", "mov")         //Quicktime (mov)
	fileTypeMap.Store("FF575043", "wpd")         //WordPerfect (wpd)
	fileTypeMap.Store("CFAD12FEC5FD746F", "dbx") //Outlook Express (dbx)
	fileTypeMap.Store("2142444E", "pst")         //Outlook (pst)
	fileTypeMap.Store("AC9EBD8F", "qdf")         //Quicken (qdf)
	fileTypeMap.Store("E3828596", "pwl")         //Windows Password (pwl)
	fileTypeMap.Store("2E7261FD", "ram")         //Real Audio (ram)
}

// 获取前面结果字节的二进制
func bytesToHexString(src []byte) string {
	res := bytes.Buffer{}
	if src == nil || len(src) <= 0 {
		return ""
	}
	temp := make([]byte, 0)
	for _, v := range src {
		sub := v & 0xFF
		hv := hex.EncodeToString(append(temp, sub))
		if len(hv) < 2 {
			res.WriteString(strconv.FormatInt(int64(0), 10))
		}
		res.WriteString(hv)
	}
	return res.String()
}

// GetFileType 用文件前面几个字节来判断
// fSrc: 文件字节流（就用前面几个字节）
func GetFileType(fSrc []byte) string {
	var fileType string
	fileCode := bytesToHexString(fSrc)

	fileTypeMap.Range(func(key, value interface{}) bool {
		k := key.(string)
		v := value.(string)
		if strings.HasPrefix(fileCode, strings.ToLower(k)) ||
			strings.HasPrefix(k, strings.ToLower(fileCode)) {
			fileType = v
			return false
		}
		return true
	})
	return fileType
}

func Base64ToMultipartFile(base64Data string) (f multipart.File, fileName string, err error) {
	// 解码 Base64 数据
	imageBytes, err := base64.StdEncoding.DecodeString(base64Data)
	if err != nil {
		return nil, "", err
	}
	// 创建临时文件
	tempFile, err := os.CreateTemp("", "base64-")
	if err != nil {
		return
	}
	// 将数据写入临时文件
	if _, err := tempFile.Write(imageBytes); err != nil {
		_ = tempFile.Close()
		return nil, "", err
	}

	// 将文件指针移动到文件开始位置
	if _, err := tempFile.Seek(0, 0); err != nil {
		_ = tempFile.Close()
		return nil, "", err
	}
	return tempFile, tempFile.Name(), nil

}

func IsAudioFile(file multipart.File) (b bool, fileType string) {
	// 读取文件前 512 个字节
	head := make([]byte, 512)
	if _, err := file.Read(head); err != nil {
		return false, ""
	}
	// 将文件的读取位置重置回开始
	file.Seek(0, io.SeekStart)
	// 获取文件类型
	fileType = http.DetectContentType(head)
	return strings.HasPrefix(fileType, "audio"), fileType
}

type probeFormat struct {
	Duration string `json:"duration"`
}

type probeData struct {
	Format probeFormat `json:"format"`
}

// probeOutputDuration 获取音频文件时长
func probeOutputDuration(a string) (float64, error) {
	pd := probeData{}
	err := json.Unmarshal([]byte(a), &pd)
	if err != nil {
		err = errors.Wrap(err, "failed to unmarshal ffmpeg output")
		return 0, err
	}
	f, err := strconv.ParseFloat(pd.Format.Duration, 64)
	if err != nil {
		err = errors.WithMessage(err, "failed to parse duration")
		return 0, err
	}
	return f, nil
}

func GetAudioDuration(file multipart.File) (duration float64, err error) {
	// 创建临时文件
	tempFile, err := os.CreateTemp("/tmp", "upload-audio-*.tmp")
	if err != nil {
		return
	}
	defer os.Remove(tempFile.Name())
	defer func(tempFile *os.File) {
		_ = tempFile.Close()
	}(tempFile)
	_, err = io.Copy(tempFile, file)
	if err != nil {
		return
	}
	// 获取音频时长
	var probe string
	probe, err = ffmpeg_go.Probe(tempFile.Name())
	if err != nil {
		return
	}
	duration, err = probeOutputDuration(probe)
	if err != nil {
		return
	}
	return duration, nil
}

func probeDuration(filePath string) (duration float64, err error) {
	// 获取音频时长
	var probe string
	probe, err = ffmpeg_go.Probe(filePath)
	if err != nil {
		err = errors.Wrap(err, "failed to probe audio file")
		return
	}
	return probeOutputDuration(probe)
}

// ConvertAudioToWav 将音频文件转换成wav格式
func ConvertAudioToWav(file []byte) (convertByte []byte, err error) {
	// 创建临时文件
	tempFile, err := os.CreateTemp("/tmp", "upload-audio-*.tmp")
	if err != nil {
		return
	}
	defer os.Remove(tempFile.Name())
	defer func(tempFile *os.File) {
		_ = tempFile.Close()
	}(tempFile)
	_, err = tempFile.Write(file)
	if err != nil {
		return
	}
	// 转换音频格式
	output := tempFile.Name() + ".wav"
	if err = ffmpeg_go.Input(tempFile.Name()).
		Output(output).
		OverWriteOutput().
		Run(); err != nil {
		return
	}
	// 读取转换后的wav文件
	convertByte, err = os.ReadFile(output)
	if err != nil {
		return
	}
	return convertByte, nil
}

// ConvertAudioToMp3Byte 将音频文件转换成mp3格式
func ConvertAudioToMp3Byte(file []byte) (convertByte []byte, err error) {
	// 创建临时文件
	tempFile, err := os.CreateTemp("/tmp", "upload-audio-*.tmp")
	if err != nil {
		err = errors.WithMessagef(err, "failed to create temp file")
		return
	}
	defer os.Remove(tempFile.Name())
	defer func(tempFile *os.File) {
		_ = tempFile.Close()
	}(tempFile)
	_, err = tempFile.Write(file)
	if err != nil {
		err = errors.WithMessagef(err, "failed to write data to temp file")
		return
	}
	// 转换音频格式
	output := tempFile.Name() + ".mp3"
	if err = ffmpeg_go.Input(tempFile.Name()).
		Output(output, ffmpeg_go.KwArgs{"c:a": "libmp3lame", "f": "mp3"}).
		OverWriteOutput().
		Run(); err != nil {
		err = errors.WithMessagef(err, "failed to convert audio to mp3: %s", output)
		return
	}
	// 读取转换后的mp3文件
	convertByte, err = os.ReadFile(output)
	if err != nil {
		err = errors.WithMessagef(err, "failed to read converted mp3 file: %s", output)
		return
	}
	return convertByte, nil
}

// ConvertAudioToMp3 将音频文件转换成mp3格式并读取时长
func ConvertAudioToMp3(file multipart.File) (convert multipart.File, duration float64, err error) {
	// 创建临时文件
	tempFile, err := os.CreateTemp("/tmp", "upload-audio-*.tmp")
	if err != nil {
		return
	}
	defer func(tempFile *os.File) {
		_ = tempFile.Close()
	}(tempFile)
	fileBytes, err := io.ReadAll(file)
	if err != nil {
		return
	}
	// 将音频数据写入临时文件
	if _, err = tempFile.Write(fileBytes); err != nil {
		return
	}
	// 转换音频格式
	output := tempFile.Name() + ".mp3"
	if err = ffmpeg_go.Input(tempFile.Name()).
		Output(output, ffmpeg_go.KwArgs{"c:a": "libmp3lame"}).
		OverWriteOutput().
		Run(); err != nil {
		return
	}
	duration, err = probeDuration(output)
	if err != nil {
		return
	}
	// 打开临时文件并返回 *os.File 类型
	convert, err = os.Open(output)
	if err != nil {
		return
	}
	return convert, duration, nil
}

// GetFileTypeName 获取文件类型名
func GetFileTypeName(file *os.File) (res string, err error) {
	buffer := make([]byte, 512)
	_, err = file.Read(buffer)
	if err != nil && err != io.EOF {
		err = errors.Wrap(err, "Error reading the file")
		return
	}
	var fileTypeName string

	fileType := http.DetectContentType(buffer)
	switch fileType {
	case "application/pdf":
		fileTypeName = "pdf"
		break
	case "application/msword", "application/vnd.openxmlformats-officedocument.wordprocessingml.document":
		fileTypeName = "doc"
		break
	case "application/vnd.ms-excel", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":
		fileTypeName = "xls"
		break
	default:
		err = errors.Wrap(err, "")
	}
	return fileTypeName, nil
}

func Base64ToMultipartFileAndHeader(base64Data string, outFileName string, fileType string) (multipart.File, *multipart.FileHeader, error) {
	// 解码 Base64 数据
	imageBytes, err := base64.StdEncoding.DecodeString(base64Data)
	if err != nil {
		return nil, nil, err
	}

	// 创建临时文件
	tempFile, err := os.CreateTemp("", "base64-")
	if err != nil {
		return nil, nil, err
	}
	defer func(tempFile *os.File) {
		_ = tempFile.Close()
	}(tempFile)

	// 将数据写入临时文件
	if _, err := tempFile.Write(imageBytes); err != nil {
		return nil, nil, err
	}

	// 打开临时文件并返回 *os.File 类型
	multipartFile, err := os.Open(tempFile.Name())
	if err != nil {
		return nil, nil, err
	}

	fileHeader := &multipart.FileHeader{ //构造一个head
		Filename: outFileName, //"out.png"
		Size:     int64(len(imageBytes)),
		Header: map[string][]string{
			"Content-Type": {fileType}, // 假设图片是PNG格式 "image/png"
		},
	}

	return multipartFile, fileHeader, nil
}

// Base64ToFile 将 Base64 编码的字符串转换为 os.File
func Base64ToFile(base64Str, fileName string) (*os.File, error) {
	// 解码 Base64 字符串
	data, err := base64.StdEncoding.DecodeString(base64Str)
	if err != nil {
		return nil, fmt.Errorf("failed to decode base64 string: %w", err)
	}

	// 创建临时文件
	tempFile, err := os.CreateTemp("", fileName)
	if err != nil {
		return nil, fmt.Errorf("failed to create temp file: %w", err)
	}
	// 将二进制数据写入临时文件
	if _, err := tempFile.Write(data); err != nil {
		_ = tempFile.Close()
		return nil, fmt.Errorf("failed to write data to temp file: %w", err)
	}

	// 将文件指针移动到文件开始位置
	if _, err := tempFile.Seek(0, 0); err != nil {
		_ = tempFile.Close()
		return nil, fmt.Errorf("failed to seek temp file: %w", err)
	}

	return tempFile, nil
}

// GetAudioFormat 获取音频文件格式
func GetAudioFormat(file *os.File) (format string) {
	// 读取文件前 512 个字节
	head := make([]byte, 512)
	if _, err := file.Read(head); err != nil {
		err = errors.WithMessage(err, "failed to read file")
		return
	}
	// 将文件的读取位置重置回开始
	_, _ = file.Seek(0, io.SeekStart)
	// 获取文件类型
	return http.DetectContentType(head)
}

// GetAudioSampleRate 获取音频文件采样率
func GetAudioSampleRate(file *os.File) (sampleRate int, err error) {
	// 获取音频采样率
	probe, err := ffmpeg_go.Probe(file.Name())
	if err != nil {
		err = errors.WithMessage(err, "failed to probe audio file")
		return
	}
	return probeOutputSampleRate(probe)
}

type AudioInfo struct {
	Streams []struct {
		Index          int    `json:"index"`
		CodecName      string `json:"codec_name"`
		CodecLongName  string `json:"codec_long_name"`
		CodecType      string `json:"codec_type"`
		CodecTagString string `json:"codec_tag_string"`
		CodecTag       string `json:"codec_tag"`
		SampleFmt      string `json:"sample_fmt"`
		SampleRate     string `json:"sample_rate"`
		Channels       int    `json:"channels"`
		ChannelLayout  string `json:"channel_layout"`
		BitsPerSample  int    `json:"bits_per_sample"`
		InitialPadding int    `json:"initial_padding"`
		RFrameRate     string `json:"r_frame_rate"`
		AvgFrameRate   string `json:"avg_frame_rate"`
		TimeBase       string `json:"time_base"`
		StartPts       int    `json:"start_pts"`
		StartTime      string `json:"start_time"`
		DurationTs     int    `json:"duration_ts"`
		Duration       string `json:"duration"`
		BitRate        string `json:"bit_rate"`
		Disposition    struct {
			Default         int `json:"default"`
			Dub             int `json:"dub"`
			Original        int `json:"original"`
			Comment         int `json:"comment"`
			Lyrics          int `json:"lyrics"`
			Karaoke         int `json:"karaoke"`
			Forced          int `json:"forced"`
			HearingImpaired int `json:"hearing_impaired"`
			VisualImpaired  int `json:"visual_impaired"`
			CleanEffects    int `json:"clean_effects"`
			AttachedPic     int `json:"attached_pic"`
			TimedThumbnails int `json:"timed_thumbnails"`
			NonDiegetic     int `json:"non_diegetic"`
			Captions        int `json:"captions"`
			Descriptions    int `json:"descriptions"`
			Metadata        int `json:"metadata"`
			Dependent       int `json:"dependent"`
			StillImage      int `json:"still_image"`
		} `json:"disposition"`
	} `json:"streams"`
	Format struct {
		Filename       string `json:"filename"`
		NbStreams      int    `json:"nb_streams"`
		NbPrograms     int    `json:"nb_programs"`
		NbStreamGroups int    `json:"nb_stream_groups"`
		FormatName     string `json:"format_name"`
		FormatLongName string `json:"format_long_name"`
		StartTime      string `json:"start_time"`
		Duration       string `json:"duration"`
		Size           string `json:"size"`
		BitRate        string `json:"bit_rate"`
		ProbeScore     int    `json:"probe_score"`
		Tags           struct {
			Encoder string `json:"encoder"`
		} `json:"tags"`
	} `json:"format"`
}

// GetAudioInfo 获取音频文件信息
func GetAudioInfo(audioData []byte) (info AudioInfo, err error) {
	// 获取音频采样率
	file, err := os.CreateTemp("", "audio-")
	if err != nil {
		return
	}
	defer func(file *os.File) {
		_ = file.Close()
		_ = os.Remove(file.Name())
	}(file)
	_, err = file.Write(audioData)

	probe, err := ffmpeg_go.Probe(file.Name())
	if err != nil {
		err = errors.WithMessage(err, "failed to probe audio file")
		return
	}
	err = json.Unmarshal([]byte(probe), &info)
	return
}

// GetAudioInfoAndToMp3 获取音频信息，如果不是8k/16k 单声道，则将其转换为 8k 单声道 mp3
func GetAudioInfoAndToMp3(audioData []byte, ext string) (info AudioInfo, convertedAudioData []byte, err error) {
	file, err := os.CreateTemp("", "audio-")
	if err != nil {
		return
	}
	defer func(file *os.File) {
		_ = file.Close()
		_ = os.Remove(file.Name())
	}(file)

	if _, err = file.Write(audioData); err != nil {
		return
	}

	// 将PCM包装成WAV文件
	wavFileName := file.Name() + ".wav"
	cmd := ffmpeg_go.Input(file.Name(), ffmpeg_go.KwArgs{"f": "s16le", "ar": 8000, "ac": 1}).
		Output(wavFileName).
		OverWriteOutput().ErrorToStdOut()

	if err := cmd.Run(); err != nil {
		err = errors.New("failed to convert PCM to WAV: " + err.Error())
		return info, audioData, err
	}

	// 确保在处理完成后删除临时生成的WAV文件
	defer func() {
		_ = os.Remove(wavFileName)
	}()

	// 获取音频信息
	probe, err := ffmpeg_go.Probe(wavFileName)
	if err != nil {
		err = errors.New("failed to probe audio file: " + err.Error())
		return
	}

	err = json.Unmarshal([]byte(probe), &info)
	if err != nil {
		return
	}

	sampleRate := info.Streams[0].SampleRate
	channels := info.Streams[0].Channels

	isMono := channels == 1
	is8kOr16k := sampleRate == "8000" || sampleRate == "16000"

	if !isMono || !is8kOr16k {
		// 转为8k 单声道 原扩展名文件
		outputFileName := uuid.NewString() + fmt.Sprintf("_converted.%s", ext)
		cmd := ffmpeg_go.Input(file.Name()).
			Output(outputFileName,
				ffmpeg_go.KwArgs{"ar": 8000, "ac": 1, "f": ext}).
			OverWriteOutput().ErrorToStdOut()

		if err := cmd.Run(); err != nil {
			err = errors.New("failed to convert audio: " + err.Error())
			return info, audioData, err
		}

		convertedAudioData, err = os.ReadFile(outputFileName)
		if err != nil {
			err = errors.New("failed to read converted audio file: " + err.Error())
			return
		}

		// Re-probe the converted file for updated info
		probe, err = ffmpeg_go.Probe(outputFileName)
		if err != nil {
			err = errors.New("failed to probe converted audio file: " + err.Error())
			return
		}

		// Update the info with the new data from the converted file
		err = json.Unmarshal([]byte(probe), &info)

		defer func() {
			_ = os.Remove(outputFileName)
		}()

		fmt.Println("useFfmpeg.GetAudioInfoAndToMp3", "音频转为8k单声道")
	} else {
		fmt.Println("useFfmpeg.GetAudioInfoAndToMp3", "音频原文件返回")
		convertedAudioData = audioData
	}

	return
}

// ChangeToWav 不管是啥，转为16k 单声道 wav
func ChangeToWav(audioData []byte) (convertedAudioData io.Reader, err error) {
	// 创建临时文件
	file, err := os.CreateTemp("", "audio-")
	if err != nil {
		return nil, err
	}
	defer func(file *os.File) {
		_ = file.Close()
		_ = os.Remove(file.Name())
	}(file)

	if _, err = file.Write(audioData); err != nil {
		return nil, err
	}

	outputBuffer := &bytes.Buffer{}

	cmd := ffmpeg_go.Input(file.Name(), ffmpeg_go.KwArgs{"f": "s16le", "ar": 16000, "ac": 1}).
		Output("pipe:", ffmpeg_go.KwArgs{"ar": 16000, "ac": 1, "f": "wav"}).
		OverWriteOutput().ErrorToStdOut().
		WithOutput(outputBuffer)

	if err := cmd.Run(); err != nil {
		err = errors.New("failed to convert to wav: " + err.Error())
		return nil, err
	}

	return bytes.NewReader(outputBuffer.Bytes()), nil

}

func ChangeToWavAndSave(audioData []byte) (convertedAudioData io.Reader, err error) {
	// 创建临时输入文件
	inputFile, err := os.CreateTemp("", "audio-input-")
	if err != nil {
		return nil, err
	}
	defer func(inputFile *os.File) {
		_ = inputFile.Close()
		_ = os.Remove(inputFile.Name())
	}(inputFile)

	if _, err = inputFile.Write(audioData); err != nil {
		return nil, err
	}

	outputFileName := fmt.Sprintf("/tmp/asr_audio_to_wav_%s.wav", uuid.NewString())
	outputFile, err := os.Create(outputFileName)
	if err != nil {
		return nil, err
	}
	defer func(outputFile *os.File) {
		_ = outputFile.Close()
		_ = os.Remove(outputFileName)
	}(outputFile)

	cmd := ffmpeg_go.Input(inputFile.Name(), ffmpeg_go.KwArgs{"f": "s16le", "ar": 16000, "ac": 1}).
		Output(outputFile.Name(), ffmpeg_go.KwArgs{"ar": 16000, "ac": 1, "f": "wav"}).
		OverWriteOutput().ErrorToStdOut()

	if err := cmd.Run(); err != nil {
		err = errors.New("failed to convert to wav: " + err.Error())
		return nil, err
	}

	wavData, err := os.ReadFile(outputFile.Name())
	if err != nil {
		return nil, errors.New("failed to read converted wav file: " + err.Error())
	}

	return bytes.NewReader(wavData), nil
}

// ChangeToWavInBuffer 音频格式转换
func ChangeToWavInBuffer(audioData []byte) (convertedAudioData io.Reader, err error) {
	// 创建输入缓冲区
	inputBuffer := bytes.NewReader(audioData)

	// 创建输出缓冲区
	var outputBuffer bytes.Buffer

	// 使用 ffmpeg 的 pipe 协议处理内存中的数据
	err = ffmpeg_go.Input("pipe:0", ffmpeg_go.KwArgs{
		"f":  "s16le",
		"ar": 16000,
		"ac": 1,
	}).
		Output("pipe:1", ffmpeg_go.KwArgs{
			"ar": 16000,
			"ac": 1,
			"f":  "wav",
		}).
		WithInput(inputBuffer).
		WithOutput(&outputBuffer).
		Run()

	if err != nil {
		return nil, errors.New("failed to convert to wav: " + err.Error())
	}

	return bytes.NewReader(outputBuffer.Bytes()), nil
}

// SaveAudioToTemp 音频临时存储
func SaveAudioToTemp(audioData []byte, ext string) (string, error) {
	tempFileName := fmt.Sprintf("asr_audio_%s.%s", uuid.NewString(), ext)
	tmpFilePath := filepath.Join("/tmp", tempFileName)
	tmpFile, err := os.Create(tmpFilePath)

	if err != nil {
		return "", fmt.Errorf("failed to create temp file: %v", err)
	}
	defer tmpFile.Close()

	// Write the audio data to the temporary file
	if _, err = tmpFile.Write(audioData); err != nil {
		return "", fmt.Errorf("failed to write audio data to temp file: %v", err)
	}

	return tmpFile.Name(), nil
}

// probeOutputSampleRate 获取音频文件采样率
func probeOutputSampleRate(a string) (int, error) {
	re := regexp.MustCompile(`(\d+)\s+Hz`)
	matches := re.FindStringSubmatch(a)
	if len(matches) < 2 {
		return 0, fmt.Errorf("sample rate not found in ffmpeg output")
	}

	sampleRate, err := strconv.Atoi(matches[1])
	if err != nil {
		return 0, fmt.Errorf("invalid sample rate: %w", err)
	}

	return sampleRate, nil
}

// Base64ToReader 将 Base64 数据转换为 io.Reader
func Base64ToReader(base64Data string) (io.Reader, error) {
	// 解码 Base64 数据
	imageBytes, err := base64.StdEncoding.DecodeString(base64Data)
	if err != nil {
		return nil, err
	}

	// 将解码后的字节数组转换为 io.Reader
	reader := bytes.NewReader(imageBytes)
	return reader, nil
}
