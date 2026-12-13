// Generated Code Do Not Modify
// jpackage org.allbinary.graphics.form.item

// jclass ABTextItem extends CustomCustomItem implements ABCustomItemInterface
var ABTextItem__sinit int64 = 0
func ABTextItem__clinit() int64 {
    if (ABTextItem__sinit != 0) {
        return 0
    }
    ABTextItem__sinit = 1
    CustomCustomItem__clinit()
    return 0
    return 0
}
func ABTextItem__initFields(this int64) int64 {
    return 0
    return 0
}
func ABTextItem__init_5(this int64, p_label int64, p_layout int64, p_altText int64, p_backgroundBasicColor int64, p_foregroundBasicColor int64) int64 {
    var l_label int64 = p_label
    _ = l_label
    var l_layout int64 = p_layout
    _ = l_layout
    var l_altText int64 = p_altText
    _ = l_altText
    var l_backgroundBasicColor int64 = p_backgroundBasicColor
    _ = l_backgroundBasicColor
    var l_foregroundBasicColor int64 = p_foregroundBasicColor
    _ = l_foregroundBasicColor
        CustomCustomItem__init_3(this, l_label, l_backgroundBasicColor, l_foregroundBasicColor)
        if (jexc != 0) {
    return 0
    }
        ABTextItem__initFields(this)
    return 0
    return 0
}
func ABTextItem__new_5(p_label int64, p_layout int64, p_altText int64, p_backgroundBasicColor int64, p_foregroundBasicColor int64) int64 {
    ABTextItem__clinit()
    var this int64 = jnew(jcid_ABTextItem, jsize_ABTextItem)
    _ = this
    ABTextItem__init_5(this, p_label, p_layout, p_altText, p_backgroundBasicColor, p_foregroundBasicColor)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ABTextItem__m_keyPressed_1__pI(this int64, p_keyCode int64) int64 {
    var l_keyCode int64 = p_keyCode
    _ = l_keyCode
    return 0
    return 0
}
func ABTextItem__m_paintUnselected_3__pOII(this int64, p_graphics int64, p_x int64, p_y int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
    return 0
    return 0
}
func ABTextItem__m_getLabelStringComponent_0(this int64) int64 {
        return ABStringComponent__sget_NULL_STRING_COMPONENT()
    return 0
    return 0
}
func ABTextItem__m_getMinimumWidth_0(this int64) int64 {
        return CustomCustomItem__m_getMinimumWidth_0(this)
    return 0
    return 0
}
func ABTextItem__m_getMinimumHeight_0(this int64) int64 {
        return CustomCustomItem__m_getMinimumHeight_0(this)
    return 0
    return 0
}
func ABTextItem__m_getLabel_0(this int64) int64 {
        return CustomCustomItem__m_getLabel_0(this)
    return 0
    return 0
}
func ABTextItem__m_paintXY_3__pOII(this int64, p_graphics int64, p_x int64, p_y int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        CustomCustomItem__m_paintXY_3__hOII__xGraphics_int_int(this, l_graphics, l_x, l_y)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

