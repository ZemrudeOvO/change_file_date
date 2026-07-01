package main

import (
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"golang.org/x/sys/windows"
)

const timeLayout = "2006-01-02 15:04:05"


func getFileTimes(path string) (creation, access, write time.Time, err error) {
	ptr, e := windows.UTF16PtrFromString(path)
	if e != nil {
		return time.Time{}, time.Time{}, time.Time{}, e
	}
	handle, e := windows.CreateFile(
		ptr,
		windows.GENERIC_READ,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE,
		nil,
		windows.OPEN_EXISTING,
		windows.FILE_ATTRIBUTE_NORMAL,
		0,
	)
	if e != nil {
		return time.Time{}, time.Time{}, time.Time{}, e
	}
	defer func() { _ = windows.CloseHandle(handle) }()

	var ct, at, wt windows.Filetime
	e = windows.GetFileTime(handle, &ct, &at, &wt)
	if e != nil {
		return time.Time{}, time.Time{}, time.Time{}, e
	}

	creation = time.Unix(0, ct.Nanoseconds()).Local()
	access = time.Unix(0, at.Nanoseconds()).Local()
	write = time.Unix(0, wt.Nanoseconds()).Local()
	return
}

func setFileTimes(path string, creation, access, write time.Time) error {
	ptr, e := windows.UTF16PtrFromString(path)
	if e != nil {
		return e
	}
	handle, e := windows.CreateFile(
		ptr,
		windows.GENERIC_WRITE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE,
		nil,
		windows.OPEN_EXISTING,
		windows.FILE_ATTRIBUTE_NORMAL,
		0,
	)
	if e != nil {
		return e
	}
	defer func() { _ = windows.CloseHandle(handle) }()

	cf := windows.NsecToFiletime(creation.UnixNano())
	af := windows.NsecToFiletime(access.UnixNano())
	wf := windows.NsecToFiletime(write.UnixNano())

	return windows.SetFileTime(handle, &cf, &af, &wf)
}

func main() {
	myApp := app.New()
	myWin := myApp.NewWindow("File Time Editor")

	targetFile := ""

	fileLabel := widget.NewLabel("(No file selected)")
	fileLabel.Truncation = fyne.TextTruncateEllipsis

	nowStr := time.Now().Format(timeLayout)

	crEntry := widget.NewEntry()
	crEntry.SetText(nowStr)
	crEntry.SetPlaceHolder(timeLayout)

	acEntry := widget.NewEntry()
	acEntry.SetText(nowStr)
	acEntry.SetPlaceHolder(timeLayout)

	wrEntry := widget.NewEntry()
	wrEntry.SetText(nowStr)
	wrEntry.SetPlaceHolder(timeLayout)

	status := widget.NewLabel("")

	applyBtn := widget.NewButton("Apply", func() {
		if targetFile == "" {
			dialog.ShowError(fmt.Errorf("no file selected"), myWin)
			return
		}

		cr, err1 := time.ParseInLocation(timeLayout, crEntry.Text, time.Local)
		ac, err2 := time.ParseInLocation(timeLayout, acEntry.Text, time.Local)
		wr, err3 := time.ParseInLocation(timeLayout, wrEntry.Text, time.Local)

		if err1 != nil || err2 != nil || err3 != nil {
			dialog.ShowError(
				fmt.Errorf("invalid datetime format, use: %s", timeLayout),
				myWin,
			)
			return
		}

		if e := setFileTimes(targetFile, cr, ac, wr); e != nil {
			dialog.ShowError(
				fmt.Errorf("failed to set file times: %v", e),
				myWin,
			)
			return
		}

		status.SetText("Updated at " + time.Now().Format("15:04:05"))
		dialog.ShowInformation("Success", "File timestamps have been updated.", myWin)
	})
	applyBtn.Disable()

	loadFile := func(path string) {
		cr, ac, wr, e := getFileTimes(path)
		if e != nil {
			dialog.ShowError(
				fmt.Errorf("failed to read file times: %v", e),
				myWin,
			)
			return
		}
		targetFile = path
		fileLabel.SetText(path)
		crEntry.SetText(cr.Format(timeLayout))
		acEntry.SetText(ac.Format(timeLayout))
		wrEntry.SetText(wr.Format(timeLayout))
		status.SetText("")
		applyBtn.Enable()
	}

	browseBtn := widget.NewButton("Browse...", func() {
		dialog.ShowFileOpen(func(reader fyne.URIReadCloser, e error) {
			if e != nil {
				dialog.ShowError(e, myWin)
				return
			}
			if reader == nil {
				return
			}
			defer func() { _ = reader.Close() }()
			loadFile(reader.URI().Path())
		}, myWin)
	})

	form := container.NewVBox(
		widget.NewLabelWithStyle("File:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		container.NewBorder(nil, nil, nil, browseBtn, fileLabel),
		widget.NewSeparator(),
		widget.NewLabel("Creation Time:"),
		crEntry,
		widget.NewLabel("Last Write (Modified) Time:"),
		wrEntry,
		widget.NewLabel("Last Access Time:"),
		acEntry,
		widget.NewSeparator(),
		container.NewHBox(status, applyBtn),
	)

	myWin.SetContent(container.NewPadded(form))
	myWin.Resize(fyne.NewSize(560, 360))
	myWin.ShowAndRun()
}
