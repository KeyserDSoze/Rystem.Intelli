package infrastructures

import "os/exec"

func psTable(script string) []string {
	return []string{"-NoLogo", "-NoProfile", "-NonInteractive", "-OutputFormat", "Text", "-Command", script + " | Format-Table -AutoSize | Out-String -Width 200"}
}

// inspectCommand maps a diagnostic kind to a fixed, read-only command line for the platform.
// "powershell" as the name means the PowerShell interpreter found by powershellExe.
func inspectCommand(goos, kind string) (string, []string, bool) {
	switch goos {
	case "darwin":
		switch kind {
		case "services":
			return "launchctl", []string{"list"}, true
		case "processes":
			return "ps", []string{"-axo", "pid,pcpu,pmem,comm", "-r"}, true
		case "ports":
			return "lsof", []string{"-nP", "-iTCP", "-sTCP:LISTEN"}, true
		case "containers":
			return "docker", []string{"ps", "--format", "{{.Names}} {{.Image}} {{.Status}}"}, true
		case "disks":
			return "df", []string{"-h"}, true
		}
	case "windows":
		switch kind {
		case "services":
			return "powershell", psTable("Get-Service | Sort-Object Status,Name | Select-Object -First 80 Status,Name,DisplayName"), true
		case "processes":
			return "powershell", psTable("Get-Process | Sort-Object CPU -Descending | Select-Object -First 30 Id,ProcessName,CPU,WorkingSet"), true
		case "ports":
			return "powershell", psTable("Get-NetTCPConnection -State Listen | Sort-Object LocalPort | Select-Object -First 60 LocalAddress,LocalPort,OwningProcess"), true
		case "containers":
			return "docker", []string{"ps", "--format", "{{.Names}} {{.Image}} {{.Status}}"}, true
		case "disks":
			return "powershell", psTable("Get-Volume | Select-Object DriveLetter,FileSystemLabel,FileSystem,SizeRemaining,Size"), true
		}
	default:
		switch kind {
		case "services":
			return "systemctl", []string{"list-units", "--type=service", "--all", "--no-pager", "--no-legend", "--plain"}, true
		case "processes":
			return "ps", []string{"-eo", "pid,comm,pcpu,pmem", "--sort=-pcpu"}, true
		case "ports":
			return "ss", []string{"-lntu"}, true
		case "containers":
			return "docker", []string{"--host", "unix:///var/run/docker.sock", "ps", "--format", "{{.Names}} {{.Image}} {{.Status}}"}, true
		case "disks":
			return "lsblk", []string{"-o", "NAME,SIZE,TYPE,MOUNTPOINTS"}, true
		}
	}
	return "", nil, false
}

// diagnosticBin resolves the executable: fixed system directories on Unix, PATH for
// docker and the discovered PowerShell on Windows.
func diagnosticBin(name string) string {
	switch {
	case name == "powershell":
		return powershellExe()
	case name == "docker" && runtimeGOOS() != "linux":
		if p, e := exec.LookPath("docker"); e == nil {
			return p
		}
		return ""
	case runtimeGOOS() == "darwin" && name == "lsof":
		return nativeBin("lsof")
	}
	return fixedBin(name)
}
