package main

// Keep the initial window's logical size on scaled displays without placing
// it beyond the usable desktop on smaller screens.
func initialSize(dpi, width, height uint) (uint, uint) {
	if dpi < 96 || dpi > 960 {
		dpi = 96
	}
	fit := func(logical, available uint) uint {
		size := (logical*dpi + 48) / 96
		if available > 0 && size > available {
			return available
		}
		return size
	}
	return fit(1180, width), fit(760, height)
}
