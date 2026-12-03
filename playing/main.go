package main

import (
    "encoding/json"
    "flag"
    "fmt"
    "net/url"
    "os"
    "strconv"
    "strings"
    "time"
    "github.com/shumatech/wiimplay/wiimdev"
)

type DeviceJson struct {
    Name  string `json:"name"`
    Model string `json:"model"`
    Uuid  string `json:"uuid"`
    Url   string `json:"url"`
}

type TrackJson struct {
    Title       string `json:"title"`
    Artist      string `json:"artist"`
    Album       string `json:"album"`
    AlbumArtUrl string `json:"album_art_url"`
    QueueIndex  int    `json:"queue_index"`
}

type PositionJson struct {
    Elapsed         string `json:"elapsed"`
    Duration        string `json:"duration"`
    ElapsedSeconds  int    `json:"elapsed_seconds"`
    DurationSeconds int    `json:"duration_seconds"`
}

type StreamJson struct {
    Quality      string `json:"quality"`
    SampleRateHz int    `json:"sample_rate_hz"`
    BitDepth     int    `json:"bit_depth"`
    BitRateKbps  int    `json:"bitrate_kbps"`
    Description  string `json:"description"`
}

type PlayingJson struct {
    Device    DeviceJson   `json:"device"`
    State     string       `json:"state"`
    Track     TrackJson    `json:"track"`
    Position  PositionJson `json:"position"`
    Stream    StreamJson   `json:"stream"`
    Volume    int          `json:"volume"`
    Mute      bool         `json:"mute"`
    Repeat    string       `json:"repeat"`
    Shuffle   bool         `json:"shuffle"`
    Equalizer *string      `json:"equalizer"`
    Input     *string      `json:"input"`
}

func usage() {
    fmt.Fprintf(os.Stderr, "Usage: %s [-compact] <device>\n\n", os.Args[0])
    fmt.Fprintf(os.Stderr, "Print what is currently playing on a WiiM device as JSON.\n\n")
    fmt.Fprintf(os.Stderr, "<device> is a UPnP description URL, or a friendly name, IP address,\n")
    fmt.Fprintf(os.Stderr, "hostname, or UUID to match against discovered devices.\n\n")
    flag.PrintDefaults()
}

func fatal(format string, args ...interface{}) {
    fmt.Fprintf(os.Stderr, "Error: " + format + "\n", args...)
    os.Exit(1)
}

func warn(format string, args ...interface{}) {
    fmt.Fprintf(os.Stderr, "Warning: " + format + "\n", args...)
}

func urlToHost(urlStr string) string {
    urlParsed, err := url.Parse(urlStr)
    if err != nil {
        return urlStr
    }
    return urlParsed.Hostname()
}

// Resolve the command line device argument to a UPnP description URL
func findDevice(arg string) (string, error) {
    if strings.HasPrefix(arg, "http://") || strings.HasPrefix(arg, "https://") {
        return arg, nil
    }

    discovers, err := wiimdev.DiscoverWiimDevices()
    if err != nil {
        return "", err
    }
    for _, discover := range discovers {
        if strings.EqualFold(discover.Name, arg) ||
           strings.EqualFold(urlToHost(discover.Url), arg) ||
           strings.EqualFold(strings.TrimPrefix(discover.Uuid, "uuid:"),
                             strings.TrimPrefix(arg, "uuid:")) {
            return discover.Url, nil
        }
    }

    if len(discovers) == 0 {
        return "", fmt.Errorf("no WiiM devices found")
    }
    msg := fmt.Sprintf("no WiiM device matches '%s'; discovered devices:", arg)
    for _, discover := range discovers {
        msg += fmt.Sprintf("\n  %s (%s)", discover.Name, urlToHost(discover.Url))
    }
    return "", fmt.Errorf("%s", msg)
}

func stateString(state wiimdev.TransportState) string {
    switch state {
        case wiimdev.StateStopped:
            return "stopped"
        case wiimdev.StatePaused:
            return "paused"
        case wiimdev.StatePlaying:
            return "playing"
        case wiimdev.StateTransitioning:
            return "transitioning"
        case wiimdev.StateNoMedia:
            return "no_media"
    }
    return "unknown"
}

func loopModeToRepeat(loopMode wiimdev.LoopMode) (repeat string, shuffle bool) {
    switch loopMode {
        case wiimdev.LoopModeAll:
            repeat = "all"
            shuffle = false
        case wiimdev.LoopModeOne:
            repeat = "one"
            shuffle = false
        case wiimdev.LoopModeAllShuffle:
            repeat = "all"
            shuffle = true
        case wiimdev.LoopModeNoneShuffle:
            repeat = "none"
            shuffle = true
        case wiimdev.LoopModeNone:
            repeat = "none"
            shuffle = false
        case wiimdev.LoopModeOneShuffle:
            repeat = "one"
            shuffle = true
        default:
            repeat = "unknown"
    }
    return
}

func formatDuration(dur time.Duration) string {
    h := int(dur.Hours())
    m := int(dur.Minutes()) % 60
    s := int(dur.Seconds()) % 60
    if h > 0 {
        return fmt.Sprintf("%d:%02d:%02d", h, m, s)
    } else {
        return fmt.Sprintf("%d:%02d", m, s)
    }
}

// Same text as the stream info line in the UI, without markup
func formatInfo(quality string, rate int, format string, bitrate int) string {
    str := ""
    sep := ""
    if quality != "" {
        str += quality
        sep = " "
    }
    if rate != 0 {
        if rate % 1000 == 0 {
            str += sep + strconv.Itoa(rate / 1000) + " kHz"
        } else if rate % 100 == 0 {
            str += fmt.Sprintf("%s%.1f kHz", sep, float32(rate) / 1000)
        } else {
            str += sep + strconv.Itoa(rate) + " Hz"
        }
        sep = ", "
    }
    if format != "" {
        str += sep + format + " bit"
        sep = ", "
    }
    if bitrate != 0 {
        str += sep + strconv.Itoa(bitrate) + " kbps"
    }
    return str
}

func main() {
    compact := flag.Bool("compact", false, "print JSON on a single line")
    flag.Usage = usage
    flag.Parse()
    if flag.NArg() != 1 {
        usage()
        os.Exit(2)
    }

    deviceUrl, err := findDevice(flag.Arg(0))
    if err != nil {
        fatal("%v", err)
    }

    device, err := wiimdev.NewWiimDevice(deviceUrl)
    if err != nil {
        fatal("cannot connect to %s: %v", deviceUrl, err)
    }

    info, err := device.GetInfo()
    if err != nil {
        fatal("cannot get info from %s: %v", deviceUrl, err)
    }

    // Metadata fails to decode when no media is loaded so leave it empty
    md := info.TrackMetadata
    if md.Error != nil {
        if info.TransportState != wiimdev.StateNoMedia {
            warn("cannot decode track metadata: %v", md.Error)
        }
        md = &wiimdev.Metadata{}
    }

    discovery := device.GetDeviceDiscovery()
    repeat, shuffle := loopModeToRepeat(info.LoopMode)
    bitDepth, _ := strconv.Atoi(md.Format)

    playing := PlayingJson{
        Device: DeviceJson{
            Name: discovery.Name,
            Model: discovery.ModelName,
            Uuid: discovery.Uuid,
            Url: discovery.Url,
        },
        State: stateString(info.TransportState),
        Track: TrackJson{
            Title: md.Title,
            Artist: md.Artist,
            Album: md.Album,
            AlbumArtUrl: md.AlbumArt,
            QueueIndex: info.Track,
        },
        Position: PositionJson{
            Elapsed: formatDuration(info.TrackUsed),
            Duration: formatDuration(info.TrackTotal),
            ElapsedSeconds: int(info.TrackUsed.Seconds()),
            DurationSeconds: int(info.TrackTotal.Seconds()),
        },
        Stream: StreamJson{
            Quality: md.Quality,
            SampleRateHz: md.Rate,
            BitDepth: bitDepth,
            BitRateKbps: md.BitRate,
            Description: formatInfo(md.Quality, md.Rate, md.Format, md.BitRate),
        },
        Volume: info.Volume,
        Mute: info.Mute,
        Repeat: repeat,
        Shuffle: shuffle,
    }

    equalizer, err := device.GetEqualizer()
    if err != nil {
        warn("cannot get equalizer: %v", err)
    } else {
        playing.Equalizer = &equalizer
    }

    input, err := device.GetAudioInput()
    if err != nil {
        warn("cannot get audio input: %v", err)
    } else {
        inputs, _ := device.GetAudioInputList()
        if input >= 0 && input < len(inputs) {
            playing.Input = &inputs[input]
        }
    }

    var data []byte
    if *compact {
        data, err = json.Marshal(playing)
    } else {
        data, err = json.MarshalIndent(playing, "", "    ")
    }
    if err != nil {
        fatal("%v", err)
    }
    fmt.Println(string(data))
}
