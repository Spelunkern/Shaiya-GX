package ui

// UI scale parts. Everything Else covers windows, the bottom bar, login and
// the rest of the interface that is not one of the named HUD pieces.
const (
	UIScaleChat = iota
	UIScaleSkills
	UIScaleChar
	UIScaleMap
	UIScaleOther
	UIScaleBottom
	UIScaleCount
)

// UserScaleRows is the User Option order.
var UserScaleRows = [UIScaleCount]int{UIScaleChar, UIScaleSkills, UIScaleBottom, UIScaleMap, UIScaleChat, UIScaleOther}

func (c *ClientSettings) ScalePart(part int) int {
	if c == nil || part < 0 || part >= UIScaleCount {
		return UIScaleDefault
	}
	return ClampUIScale(c.UIScaleParts[part])
}

// SetScalePart stores a percent. A linked slider writes the same value to
// every other linked slider.
func (c *ClientSettings) SetScalePart(part, percent int) {
	if c == nil || part < 0 || part >= UIScaleCount {
		return
	}
	percent = ClampUIScale(percent)
	if !c.UIScaleLinked[part] {
		c.UIScaleParts[part] = percent
		return
	}
	for i := 0; i < UIScaleCount; i++ {
		if c.UIScaleLinked[i] {
			c.UIScaleParts[i] = percent
		}
	}
}

// SetScaleLinked joins or leaves the linked group. Joining copies the value
// already shown by the other linked sliders.
func (c *ClientSettings) SetScaleLinked(part int, linked bool) {
	if c == nil || part < 0 || part >= UIScaleCount {
		return
	}
	c.UIScaleLinked[part] = linked
	if !linked {
		return
	}
	for i := 0; i < UIScaleCount; i++ {
		if i != part && c.UIScaleLinked[i] {
			c.UIScaleParts[part] = c.ScalePart(i)
			return
		}
	}
}

func (c *ClientSettings) FillScaleDefaults() {
	if c == nil {
		return
	}
	other := c.UIScaleParts[UIScaleOther]
	if other == 0 {
		other = UIScaleDefault
	}
	for i := 0; i < UIScaleCount; i++ {
		if c.UIScaleParts[i] == 0 {
			c.UIScaleParts[i] = other
		}
		c.UIScaleParts[i] = ClampUIScale(c.UIScaleParts[i])
	}
	c.syncLinkedScales()
}

// syncLinkedScales copies one shared percent onto every checked slider.
func (c *ClientSettings) syncLinkedScales() {
	value := -1
	for i := 0; i < UIScaleCount; i++ {
		if !c.UIScaleLinked[i] {
			continue
		}
		if value < 0 {
			value = c.ScalePart(i)
			continue
		}
		c.UIScaleParts[i] = value
	}
}
