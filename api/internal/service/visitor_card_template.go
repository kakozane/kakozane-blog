package service

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"html/template"
	"strings"
)

type VisitorCardRenderParams struct {
	CardNo      string
	Name        string
	TitleTpl    string
	Message     string
	Signature   string
	Date        string
	Theme       string
	Watermark   string
	Background  string
	HasCustomBG bool
}

type visitorCardTemplateData struct {
	CardNo      string
	TitlePrefix string
	TitleName   string
	TitleSuffix string
	Message     string
	Signature   string
	Date        string
	Theme       string
	Watermark   string
	Background  string
	HasCustomBG bool
}

var visitorCardHTMLTmpl = template.Must(template.New("visitor_card").Parse(`<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<style>
  @page { size: A4 landscape; margin: 0; }
  * { box-sizing: border-box; }
  html, body {
    margin: 0;
    padding: 0;
    width: 1122px;
    height: 793px;
    overflow: hidden;
    background: #081630;
    -webkit-print-color-adjust: exact;
    print-color-adjust: exact;
  }
  .vc-root {
    position: relative;
    width: 1122px;
    height: 793px;
    overflow: hidden;
    font-family: "Noto Sans CJK SC", "PingFang SC", "Microsoft YaHei", "Noto Sans SC", system-ui, sans-serif;
    --vc-text: #ffffff;
    --vc-muted: rgba(232, 242, 255, 0.86);
    --vc-accent: #9dd4ff;
    --vc-panel-bg: linear-gradient(155deg, rgba(16, 38, 76, 0.78), rgba(10, 25, 54, 0.68));
    --vc-panel-border: rgba(255, 255, 255, 0.42);
    --vc-wm: rgba(182, 218, 255, 0.16);
  }
  .vc-root.is-dawn {
    --vc-text: #132d4a;
    --vc-muted: rgba(19, 45, 74, 0.78);
    --vc-accent: #2768a8;
    --vc-panel-bg: linear-gradient(155deg, rgba(255, 255, 255, 0.90), rgba(244, 249, 255, 0.84));
    --vc-panel-border: rgba(255, 255, 255, 0.95);
    --vc-wm: rgba(39, 104, 168, 0.11);
  }
  .vc-bg-photo {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    object-fit: cover;
    z-index: 0;
  }
  .vc-bg-overlay {
    position: absolute;
    inset: 0;
    background: linear-gradient(180deg, rgba(8, 22, 48, 0.48), rgba(8, 22, 48, 0.28));
    z-index: 1;
  }
  .vc-bg-svg {
    position: absolute;
    inset: 0;
    width: 1122px;
    height: 793px;
    z-index: 0;
  }
  .vc-panel {
    position: absolute;
    left: 156px;
    top: 126px;
    width: 810px;
    height: 541px;
    border-radius: 28px;
    background: var(--vc-panel-bg);
    border: 1.5px solid var(--vc-panel-border);
    box-shadow: 0 24px 60px rgba(6, 18, 42, 0.28);
    padding: 46px 56px 42px;
    display: flex;
    flex-direction: column;
    justify-content: space-between;
    z-index: 2;
    overflow: hidden;
  }
  .vc-watermark {
    position: absolute;
    inset: 0;
    width: 1122px;
    height: 793px;
    pointer-events: none;
    z-index: 5;
  }
  .vc-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    font-size: 15px;
    font-weight: 600;
    letter-spacing: 2.5px;
    color: var(--vc-muted);
  }
  .vc-brand {
    display: inline-flex;
    align-items: center;
    gap: 10px;
  }
  .vc-center {
    flex: 1;
    display: flex;
    flex-direction: column;
    justify-content: center;
    align-items: center;
    text-align: center;
    min-width: 0;
    padding: 12px 0;
  }
  .vc-title {
    margin: 0;
    width: 100%;
    font-family: "Noto Serif CJK SC", "Songti SC", "SimSun", "STSong", serif;
    font-size: 64px;
    font-weight: 700;
    line-height: 1.2;
    color: var(--vc-text);
    white-space: nowrap;
  }
  .vc-name {
    color: var(--vc-accent);
  }
  .vc-divider {
    display: flex;
    align-items: center;
    gap: 16px;
    margin: 22px 0 26px;
  }
  .vc-divider-line {
    width: 132px;
    height: 1.5px;
    background: var(--vc-accent);
    opacity: 0.65;
  }
  .vc-message {
    margin: 0;
    max-width: 650px;
    font-size: 24px;
    line-height: 1.75;
    color: var(--vc-muted);
    white-space: pre-wrap;
    word-break: break-word;
    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 4;
    overflow: hidden;
  }
  .vc-footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    font-size: 18px;
    color: var(--vc-muted);
  }
</style>
</head>
<body>
<div class="vc-root {{if and (eq .Theme "dawn") (not .HasCustomBG)}}is-dawn{{end}}">
  {{if .HasCustomBG}}
    <img class="vc-bg-photo" src="{{.Background}}" alt="">
    <div class="vc-bg-overlay"></div>
  {{else if eq .Theme "dawn"}}
    <svg class="vc-bg-svg" viewBox="0 0 1122 793" xmlns="http://www.w3.org/2000/svg">
      <defs>
        <linearGradient id="skyDawn" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stop-color="#98bde2"/><stop offset="55%" stop-color="#d8e7f4"/><stop offset="100%" stop-color="#fbede4"/>
        </linearGradient>
        <radialGradient id="sunGlow" cx="25%" cy="62%" r="48%">
          <stop offset="0%" stop-color="rgba(255,222,202,0.9)"/><stop offset="100%" stop-color="rgba(255,222,202,0)"/>
        </radialGradient>
        <linearGradient id="snowGroundDawn" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stop-color="#ffffff"/><stop offset="100%" stop-color="#d9e5f1"/>
        </linearGradient>
      </defs>
      <rect width="1122" height="793" fill="url(#skyDawn)"/>
      <rect width="1122" height="793" fill="url(#sunGlow)"/>
      <path d="M-20,620 L140,420 L290,560 L470,390 L660,550 L850,410 L1020,530 L1150,430 L1150,793 L-20,793 Z" fill="#a8bed5"/>
      <path d="M-20,670 L180,500 L360,610 L570,480 L760,600 L960,470 L1150,590 L1150,793 L-20,793 Z" fill="#88a4c1"/>
      <path d="M0,650 C250,600 440,680 650,645 C860,610 1000,635 1122,605 L1122,793 L0,793 Z" fill="url(#snowGroundDawn)"/>
      <g fill="#3f5d79">
        <polygon points="56,520 12,670 100,670"/><polygon points="122,550 86,668 158,668"/>
        <polygon points="1038,498 992,650 1084,650"/><polygon points="1095,530 1058,655 1132,655"/>
      </g>
      <g fill="#ffffff" opacity="0.88">
        <polygon points="56,520 35,590 56,578 77,590"/><polygon points="122,550 105,606 122,596 139,606"/>
        <polygon points="1038,498 1016,570 1038,558 1060,570"/><polygon points="1095,530 1077,590 1095,580 1113,590"/>
        <circle cx="170" cy="110" r="2.2"/><circle cx="310" cy="70" r="1.6"/><circle cx="490" cy="95" r="2.5"/>
        <circle cx="710" cy="80" r="1.8"/><circle cx="880" cy="120" r="2.6"/><circle cx="990" cy="190" r="1.8"/>
        <circle cx="80" cy="240" r="2.1"/><circle cx="1040" cy="310" r="2.3"/><circle cx="240" cy="720" r="2.4"/><circle cx="860" cy="730" r="2.2"/>
      </g>
    </svg>
  {{else}}
    <svg class="vc-bg-svg" viewBox="0 0 1122 793" xmlns="http://www.w3.org/2000/svg">
      <defs>
        <linearGradient id="skyNight" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stop-color="#07142b"/><stop offset="56%" stop-color="#18355e"/><stop offset="100%" stop-color="#416b94"/>
        </linearGradient>
        <radialGradient id="moonGlow" cx="84%" cy="16%" r="22%">
          <stop offset="0%" stop-color="rgba(225,240,255,0.45)"/><stop offset="100%" stop-color="rgba(225,240,255,0)"/>
        </radialGradient>
        <linearGradient id="aurora1" x1="0" y1="0" x2="1" y2="0">
          <stop offset="0%" stop-color="rgba(110,255,214,0.05)"/><stop offset="50%" stop-color="rgba(110,255,214,0.34)"/><stop offset="100%" stop-color="rgba(130,190,255,0.08)"/>
        </linearGradient>
        <linearGradient id="snowGroundNight" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stop-color="#e8f1fb"/><stop offset="100%" stop-color="#b7cce2"/>
        </linearGradient>
      </defs>
      <rect width="1122" height="793" fill="url(#skyNight)"/>
      <rect width="1122" height="793" fill="url(#moonGlow)"/>
      <path d="M-40,220 C240,90 520,270 840,145 C980,90 1070,130 1160,105 L1160,185 C1040,210 920,165 780,225 C490,340 240,165 -40,290 Z" fill="url(#aurora1)"/>
      <circle cx="942" cy="118" r="38" fill="#f3f8ff"/>
      <path d="M-20,610 L140,415 L290,555 L480,385 L670,545 L860,405 L1030,525 L1150,425 L1150,793 L-20,793 Z" fill="#29486f"/>
      <path d="M-20,665 L180,495 L360,605 L570,475 L760,595 L960,465 L1150,585 L1150,793 L-20,793 Z" fill="#1c3556"/>
      <path d="M0,648 C250,598 440,678 650,643 C860,608 1000,633 1122,603 L1122,793 L0,793 Z" fill="url(#snowGroundNight)"/>
      <g fill="#152d47">
        <polygon points="56,515 12,670 100,670"/><polygon points="122,545 86,668 158,668"/>
        <polygon points="1038,495 992,650 1084,650"/><polygon points="1095,528 1058,655 1132,655"/>
      </g>
      <g fill="#ffffff" opacity="0.86">
        <polygon points="56,515 35,588 56,576 77,588"/><polygon points="122,545 105,603 122,593 139,603"/>
        <polygon points="1038,495 1016,568 1038,556 1060,568"/><polygon points="1095,528 1077,588 1095,578 1113,588"/>
        <circle cx="95" cy="78" r="1.6"/><circle cx="215" cy="112" r="2.2"/><circle cx="345" cy="54" r="1.4"/>
        <circle cx="485" cy="86" r="2.1"/><circle cx="620" cy="48" r="1.5"/><circle cx="755" cy="96" r="2.3"/>
        <circle cx="1055" cy="215" r="1.9"/><circle cx="70" cy="290" r="2.2"/><circle cx="1050" cy="360" r="2.0"/>
        <circle cx="210" cy="728" r="2.3"/><circle cx="540" cy="744" r="2.1"/><circle cx="890" cy="726" r="2.4"/>
      </g>
    </svg>
  {{end}}

  <div class="vc-panel">
    <div class="vc-header">
      <span class="vc-brand">
        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round">
          <path d="M12 2v20M4.93 7l14.14 10M19.07 7L4.93 17"/>
        </svg>
        WINTER VISITOR CARD
      </span>
      <span data-field="cardNo">No. {{.CardNo}}</span>
    </div>

    <div class="vc-center">
      <h1 class="vc-title"><span data-field="titlePrefix">{{.TitlePrefix}}</span><span class="vc-name" data-field="titleName">{{.TitleName}}</span><span data-field="titleSuffix">{{.TitleSuffix}}</span></h1>
      <div class="vc-divider" aria-hidden="true">
        <span class="vc-divider-line"></span>
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="var(--vc-accent)" stroke-width="2" stroke-linecap="round">
          <path d="M12 2v20M4.93 7l14.14 10M19.07 7L4.93 17"/>
        </svg>
        <span class="vc-divider-line"></span>
      </div>
      <p class="vc-message" data-field="message">{{.Message}}</p>
    </div>

    <div class="vc-footer">
      <span data-field="signature">{{if .Signature}}— {{.Signature}}{{end}}</span>
      <span data-field="date">{{.Date}}</span>
    </div>
  </div>

  {{if .Watermark}}
  <svg class="vc-watermark" width="1122" height="793" viewBox="0 0 1122 793" aria-hidden="true">
    <defs>
      <pattern id="vc-wm-pattern" width="420" height="210" patternUnits="userSpaceOnUse" patternTransform="rotate(-18)">
        <text x="210" y="105" text-anchor="middle" dominant-baseline="middle" font-size="22" font-weight="500" fill="var(--vc-wm)" data-field="watermark">{{.Watermark}}</text>
      </pattern>
    </defs>
    <rect width="100%" height="100%" fill="url(#vc-wm-pattern)"/>
  </svg>
  {{end}}
</div>
<script>
  (function () {
    function fitTitle() {
      var title = document.querySelector('.vc-title');
      if (!title) return;
      var size = 64;
      title.style.fontSize = size + 'px';
      while (title.scrollWidth > title.clientWidth && size > 28) {
        size -= 2;
        title.style.fontSize = size + 'px';
      }
    }
    window.__fitVisitorTitle = fitTitle;
    var ready = (document.fonts && document.fonts.ready) ? document.fonts.ready : Promise.resolve();
    ready.then(function () {
      fitTitle();
      window.__CARD_READY__ = true;
    });
  })();
</script>
</body>
</html>`))

func RenderVisitorCardHTML(params VisitorCardRenderParams) (string, error) {
	prefix, suffix, ok := strings.Cut(params.TitleTpl, "{{name}}")
	if !ok {
		prefix = params.TitleTpl
		if prefix != "" && !strings.HasSuffix(prefix, "，") && !strings.HasSuffix(prefix, ",") && !strings.HasSuffix(prefix, " ") {
			prefix += "，"
		}
		suffix = ""
	}
	wm := strings.ReplaceAll(params.Watermark, "{{name}}", params.Name)
	wm = strings.ReplaceAll(wm, "{{cardNo}}", params.CardNo)

	theme := "night"
	if params.Theme == "dawn" {
		theme = "dawn"
	}

	var buf bytes.Buffer
	err := visitorCardHTMLTmpl.Execute(&buf, visitorCardTemplateData{
		CardNo:      params.CardNo,
		TitlePrefix: prefix,
		TitleName:   params.Name,
		TitleSuffix: suffix,
		Message:     strings.TrimSpace(params.Message),
		Signature:   strings.TrimSpace(params.Signature),
		Date:        params.Date,
		Theme:       theme,
		Watermark:   strings.TrimSpace(wm),
		Background:  params.Background,
		HasCustomBG: params.HasCustomBG && params.Background != "",
	})
	if err != nil {
		return "", err
	}
	return buf.String(), nil
}

func encodeDataURI(mime string, data []byte) string {
	return fmt.Sprintf("data:%s;base64,%s", mime, base64.StdEncoding.EncodeToString(data))
}
