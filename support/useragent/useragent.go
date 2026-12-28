package useragent

import "regexp"

type pattern struct {
	name  string
	match *regexp.Regexp
}

var browsers = []pattern{
	{"Edge", regexp.MustCompile(`Edg(e|A|iOS)?/`)},
	{"Opera", regexp.MustCompile(`OPR/|Opera`)},
	{"Firefox", regexp.MustCompile(`Firefox/|FxiOS/`)},
	{"Chrome", regexp.MustCompile(`Chrome/|CriOS/`)},
	{"Safari", regexp.MustCompile(`Safari/`)},
}

var platforms = []pattern{
	{"iPhone", regexp.MustCompile(`iPhone`)},
	{"iPad", regexp.MustCompile(`iPad`)},
	{"Android", regexp.MustCompile(`Android`)},
	{"Windows", regexp.MustCompile(`Windows`)},
	{"macOS", regexp.MustCompile(`Macintosh|Mac OS X`)},
	{"Linux", regexp.MustCompile(`Linux`)},
}

type Agent struct {
	Browser  string
	Platform string
	Device   string
}

func Parse(header string) Agent {
	agent := Agent{Browser: first(browsers, header), Platform: first(platforms, header), Device: "desktop"}
	switch agent.Platform {
	case "iPhone", "iPad", "Android":
		agent.Device = "mobile"
	}

	return agent
}

func first(patterns []pattern, header string) string {
	for _, pattern := range patterns {
		if pattern.match.MatchString(header) {
			return pattern.name
		}
	}

	return ""
}
