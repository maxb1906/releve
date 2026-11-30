//go:build windows

package collect

import (
	"os"
	"runtime"
	"strconv"
	"strings"

	"github.com/maxb1906/releve/internal/snapshot"
	"github.com/maxb1906/releve/internal/winutil"
)

func init() { HostInfoFunc = windowsHost }

func windowsHost() snapshot.Host {
	h := snapshot.Host{ProcessArch: goArch(runtime.GOARCH), Arch: winutil.NativeArch(), Elevated: winutil.IsElevated()}
	h.Hostname, _ = os.Hostname()
	h.Domain = winutil.ComputerDomain()
	if u := os.Getenv("USERNAME"); u != "" {
		h.User = os.Getenv("USERDOMAIN") + `\` + u
	}
	if k, err := winutil.Open(winutil.HKLM, `SOFTWARE\Microsoft\Windows NT\CurrentVersion`, 0); err == nil {
		h.OSName = k.String("ProductName")
		h.OSDisplayVersion = k.String("DisplayVersion")
		if h.OSDisplayVersion == "" {
			h.OSDisplayVersion = k.String("ReleaseId")
		}
		build := k.String("CurrentBuildNumber")
		if build == "" {
			build = k.String("CurrentBuild")
		}
		if ubr, ok := k.Int("UBR"); ok {
			h.OSBuild = build + "." + strconv.FormatUint(ubr, 10)
		} else {
			h.OSBuild = build
		}
		h.OSEdition = k.String("EditionID")
		h.OSInstallType = k.String("InstallationType")
		// Windows 11 conserve « Windows 10 » dans ProductName.
		if n, _ := strconv.Atoi(build); n >= 22000 && h.OSInstallType != "Server" {
			h.OSName = strings.Replace(h.OSName, "Windows 10", "Windows 11", 1)
		}
		k.Close()
	}
	if k, err := winutil.Open(winutil.HKLM, `HARDWARE\DESCRIPTION\System\BIOS`, 0); err == nil {
		h.Manufacturer = k.String("SystemManufacturer")
		h.Model = k.String("SystemProductName")
		k.Close()
	}
	return h
}

func goArch(a string) string {
	switch a {
	case "amd64":
		return "x64"
	case "386":
		return "x86"
	}
	return a
}
