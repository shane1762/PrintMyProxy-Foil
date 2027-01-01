package main

import (
	"context"
	"golang.org/x/sys/windows"
	"os/exec"
	"path/filepath"
	"syscall"
)

// Only a fixed acquisition dialog is exposed. Image bytes travel over stdout.
const scanScript = `
$ErrorActionPreference='Stop'
$dialog=New-Object -ComObject WIA.CommonDialog
$png='{B96B3CAF-0728-11D3-9D7B-0000F81EF32E}'
$image=$dialog.ShowAcquireImage(1,1,1,$png,$true,$true,$false)
if ($null -eq $image) {exit 0}
if ([double]$image.Width*$image.Height -gt 48000000) {exit 2}
if ($image.FormatID -ne $png) {
 $proc=New-Object -ComObject WIA.ImageProcess
 $proc.Filters.Add($proc.FilterInfos.Item('Convert').FilterID) | Out-Null
 $proc.Filters.Item(1).Properties.Item('FormatID').Value=$png
 $image=$proc.Apply($image)
}
[byte[]]$data=$image.FileData.BinaryData
$out=[Console]::OpenStandardOutput()
$out.Write($data,0,$data.Length)
$out.Flush()
`

func init() {
	acquireScan = func(ctx context.Context) ([]byte, error) {
		dir, err := windows.GetSystemDirectory()
		if err != nil {
			return nil, err
		}
		cmd := exec.CommandContext(ctx, filepath.Join(dir, "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoLogo", "-NoProfile", "-STA", "-NonInteractive", "-Command", scanScript)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
		return cmd.Output()
	}
}
