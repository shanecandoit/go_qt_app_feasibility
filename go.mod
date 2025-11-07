module go_qt_sheets

go 1.22.4

require (
	github.com/gopherjs/gopherjs v0.0.0-20190411002643-bd77b112433e // indirect
	github.com/konsorten/go-windows-terminal-sequences v1.0.2 // indirect
	github.com/sirupsen/logrus v1.4.1 // indirect
	github.com/therecipe/qt v0.0.0-20200904063919-c0c124a5770d
	github.com/therecipe/qt/internal/binding/files/docs/5.12.0 v0.0.0-20200904063919-c0c124a5770d // indirect
	github.com/therecipe/qt/internal/binding/files/docs/5.13.0 v0.0.0-20200904063919-c0c124a5770d // indirect
	golang.org/x/crypto v0.0.0-20190418165655-df01cb2cc480 // indirect
	golang.org/x/sys v0.0.0-20190419153524-e8e3143a4f4a // indirect
	golang.org/x/tools v0.0.0-20190420181800-aa740d480789 // indirect
)

replace github.com/therecipe/qt => ./tmp_qt_repo
