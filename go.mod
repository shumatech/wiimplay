module github.com/shumatech/wiimplay

go 1.21.5

require (
	github.com/godbus/dbus/v5 v5.1.0
	github.com/gotk3/gotk3 v0.6.2
	github.com/hashicorp/golang-lru/v2 v2.0.7
	github.com/huin/goupnp v1.3.0
	github.com/quarckster/go-mpris-server v1.0.3
	gopkg.in/yaml.v3 v3.0.1
)

require golang.org/x/sync v0.0.0-20210220032951-036812b2e83c // indirect

replace github.com/gotk3/gotk3 => github.com/shumatech/gotk3 v0.0.0-20261006084353-f6ac43607cb2
