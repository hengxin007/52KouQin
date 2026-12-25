package app

import "github.com/egoist/mygo/ui"

// Brand & resource SVGs rendered directly on GPU via ui.Image / ui.Icon.
var (
	// Blue harmonica logo (multi-color SVG rendered with ui.Image)
	svgLogo = ui.MustParseSVG([]byte(`<svg viewBox="0 0 28 28" xmlns="http://www.w3.org/2000/svg">
  <defs>
    <linearGradient id="g" x1="0" y1="0" x2="1" y2="1">
      <stop offset="0%" stop-color="#3B82F6"/>
      <stop offset="100%" stop-color="#005FB8"/>
    </linearGradient>
  </defs>
  <rect x="0" y="0" width="28" height="28" rx="7" fill="url(#g)"/>
  <rect x="4" y="10" width="20" height="8" rx="2.2" fill="none" stroke="#FFFFFF" stroke-width="1.8"/>
  <rect x="7" y="12.2" width="2.4" height="3.6" rx="0.7" fill="#FFFFFF"/>
  <rect x="11" y="12.2" width="2.4" height="3.6" rx="0.7" fill="#FFFFFF"/>
  <rect x="15" y="12.2" width="2.4" height="3.6" rx="0.7" fill="#FFFFFF"/>
  <rect x="19" y="12.2" width="2.4" height="3.6" rx="0.7" fill="#FFFFFF"/>
</svg>`))

	// Official MidiShow #33AAE5 emblem (extracted verbatim from assets/midishow-logo.svg)
	svgMidiShow = ui.MustParseSVG([]byte(`<svg viewBox="0 0 160 126" xmlns="http://www.w3.org/2000/svg">
  <path fill="#33AAE5" d="M80,0C35.8,0,0,28.2,0,63s35.8,63,80,63s80-28.2,80-63S124.2,0,80,0z M132.8,97c-4,6.2-9.9,10.5-17.8,12.9c-6.7,2.1-14.2,2.6-22.4,1.7L111,82.9c0.8-1.2,1-2.5,0.7-4c-0.3-1.4-1-2.5-2.3-3.3l-0.4-0.3c-1.2-0.8-2.5-1-3.9-0.7c-1.4,0.3-2.5,1.1-3.3,2.3l-20.6,32.2c-8.3-2.3-16.3-5.9-23.9-10.9c-7.7-4.9-14.3-10.7-19.9-17.2l20.8-32.4c0.8-1.2,1-2.5,0.7-3.9c-0.3-1.4-1.1-2.5-2.3-3.3l-0.4-0.3c-1.2-0.8-2.5-1-3.9-0.7c-1.4,0.3-2.5,1.1-3.3,2.3L30.5,71.7c-4.3-7.1-6.9-14.1-7.8-21c-1.1-8.2,0.3-15.3,4.3-21.6c5-7.8,12.4-12.5,22.2-14.3c8.4-1.5,17.8-0.9,28.3,2c9.2,2.5,17.6,6.2,25,11c7.5,4.8,14.3,10.9,20.4,18.2c7,8.3,11.6,16.6,13.6,24.9C139,80.5,137.8,89.3,132.8,97z"/>
</svg>`))

	// GitHub Octocat icon (for More Resources card)
	svgGitHub = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg">
  <path fill="currentColor" d="M12 .5C5.65.5.5 5.65.5 12c0 5.09 3.29 9.4 7.86 10.92.58.11.79-.25.79-.55 0-.27-.01-1.17-.02-2.12-3.2.7-3.88-1.36-3.88-1.36-.52-1.33-1.28-1.69-1.28-1.69-1.05-.72.08-.7.08-.7 1.16.08 1.77 1.19 1.77 1.19 1.03 1.76 2.7 1.25 3.36.96.1-.75.4-1.25.73-1.54-2.55-.29-5.24-1.28-5.24-5.68 0-1.25.45-2.28 1.18-3.08-.12-.29-.51-1.46.11-3.05 0 0 .97-.31 3.17 1.18a10.96 10.96 0 0 1 5.77 0c2.2-1.49 3.16-1.18 3.16-1.18.63 1.59.24 2.76.12 3.05.74.8 1.18 1.83 1.18 3.08 0 4.41-2.69 5.39-5.25 5.67.41.36.78 1.06.78 2.13 0 1.54-.01 2.78-.01 3.16 0 .31.21.67.8.55A11.51 11.51 0 0 0 23.5 12C23.5 5.65 18.35.5 12 .5z"/>
</svg>`))

	// Crisp mechanical gear icon (Lucide-style, NOT compass/navigation)
	svgGear = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round" xmlns="http://www.w3.org/2000/svg">
  <circle cx="12" cy="12" r="3"/>
  <path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z"/>
</svg>`))

	svgMoon = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round" xmlns="http://www.w3.org/2000/svg">
  <path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"/>
</svg>`))

	svgSun = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round" xmlns="http://www.w3.org/2000/svg">
  <circle cx="12" cy="12" r="4"/>
  <path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M6.34 17.66l-1.41 1.41M19.07 4.93l-1.41 1.41"/>
</svg>`))

	svgSpeaker = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round" xmlns="http://www.w3.org/2000/svg">
  <polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5"/>
  <path d="M15.54 8.46a5 5 0 0 1 0 7.07"/>
  <path d="M19.07 4.93a10 10 0 0 1 0 14.14"/>
</svg>`))

	svgMusic = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" xmlns="http://www.w3.org/2000/svg">
  <path d="M9 18V5l12-2v13"/>
  <circle cx="6" cy="18" r="3"/>
  <circle cx="18" cy="16" r="3"/>
</svg>`))

	svgPlay = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="currentColor" xmlns="http://www.w3.org/2000/svg">
  <polygon points="6,4 20,12 6,20"/>
</svg>`))

	svgPause = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="currentColor" xmlns="http://www.w3.org/2000/svg">
  <rect x="6" y="4" width="4" height="16" rx="1"/>
  <rect x="14" y="4" width="4" height="16" rx="1"/>
</svg>`))

	svgStop = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="currentColor" xmlns="http://www.w3.org/2000/svg">
  <rect x="5" y="5" width="14" height="14" rx="2"/>
</svg>`))

	svgPrev = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="currentColor" xmlns="http://www.w3.org/2000/svg">
  <rect x="5" y="5" width="2.4" height="14" rx="1"/>
  <polygon points="18,5 9,12 18,19"/>
</svg>`))

	svgNext = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="currentColor" xmlns="http://www.w3.org/2000/svg">
  <polygon points="6,5 15,12 6,19"/>
  <rect x="16.6" y="5" width="2.4" height="14" rx="1"/>
</svg>`))

	svgWarn = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" xmlns="http://www.w3.org/2000/svg">
  <path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z"/>
  <line x1="12" y1="9" x2="12" y2="13"/>
  <line x1="12" y1="17" x2="12.01" y2="17"/>
</svg>`))

	svgExtLink = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" xmlns="http://www.w3.org/2000/svg">
  <path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/>
  <polyline points="15 3 21 3 21 9"/>
  <line x1="10" y1="14" x2="21" y2="3"/>
</svg>`))

	svgMin = ui.MustParseSVG([]byte(`<svg viewBox="0 0 12 12" fill="none" stroke="currentColor" stroke-width="1.3" xmlns="http://www.w3.org/2000/svg">
  <line x1="1.5" y1="6" x2="10.5" y2="6"/>
</svg>`))

	svgMax = ui.MustParseSVG([]byte(`<svg viewBox="0 0 12 12" fill="none" stroke="currentColor" stroke-width="1.2" xmlns="http://www.w3.org/2000/svg">
  <rect x="2" y="2" width="8" height="8" rx="1"/>
</svg>`))

	svgClose = ui.MustParseSVG([]byte(`<svg viewBox="0 0 12 12" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" xmlns="http://www.w3.org/2000/svg">
  <line x1="2.2" y1="2.2" x2="9.8" y2="9.8"/>
  <line x1="9.8" y1="2.2" x2="2.2" y2="9.8"/>
</svg>`))
)
