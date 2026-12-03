package main

import (
    "fmt"
    "io"
    "os"
    "path"
    "net/http"
    "encoding/xml"

    "github.com/huin/goupnp"
)

type ServiceXml struct {
    SCPDURL string `xml:"SCPDURL"`
}

func download(url string) (error) {
    fmt.Println("Downloading", url)
    resp, err := http.Get(url)
    if err != nil {
        return err
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return fmt.Errorf("download error: %s", resp.Status)
    }

    file, err := os.Create(path.Base(url))
    if err != nil {
        return err
    }

    _, err = io.Copy(file, resp.Body)
    if err != nil {
        return err
    }

    return nil
}

func decodeAll[T any] (reader io.Reader, name string) []T {
    var elements []T
    decoder := xml.NewDecoder(reader)
    for {
        token, err := decoder.Token()
        if err != nil {
            break
        }
        switch startElem := token.(type) {
        case xml.StartElement:
            if startElem.Name.Local == name {
                var element T
                err = decoder.DecodeElement(&element, &startElem)
                if err == nil {
                    elements = append(elements, element)
                }
            }
        }
    }
    return elements
}

func main() {
    cwd, err := os.Getwd()
    if err != nil {
        fmt.Println(err)
        return;
    }
    fmt.Println("Discovering devices")
    devices, err := goupnp.DiscoverDevices("urn:schemas-upnp-org:device:MediaRenderer:1")
    if err != nil {
        fmt.Printf("Error: %v\n", err)
        return
    }

    for _, device := range devices {
        fmt.Println("Found device at", device.Root.URLBase.Host)
        err = os.Mkdir(path.Join(cwd, device.Root.URLBase.Host), 0755)
        if err != nil {
            fmt.Println(err)
            continue
        }

        err = os.Chdir(path.Join(cwd, device.Root.URLBase.Host))
        if err != nil {
            fmt.Println(err)
            continue
        }

        err := download(device.Root.URLBase.String())
        if err != nil {
            fmt.Println(err)
            continue
        }

        url := fmt.Sprintf("%s://%s", device.Root.URLBase.Scheme, device.Root.URLBase.Host)

        reader, err := os.Open(path.Base(device.Root.URLBase.String()))
        if err != nil {
            fmt.Println(err)
            continue
        }
        defer reader.Close()

        services := decodeAll[ServiceXml](reader, "service")
        for _, service := range(services) {
            err := download(url + service.SCPDURL)
            if err != nil {
                fmt.Println(err)
            }
        }
    }
}
