// Generated Code Do Not Modify
// jpackage org.allbinary.graphics.form.item

// jclass ABTextFieldItem extends ABTextItem
// jfield ABTextFieldItem font
var ABTextFieldItem__sinit int64 = 0
func ABTextFieldItem__clinit() int64 {
    if (ABTextFieldItem__sinit != 0) {
        return 0
    }
    ABTextFieldItem__sinit = 1
    ABTextItem__clinit()
    return 0
    return 0
}
func ABTextFieldItem__initFields(this int64) int64 {
    return 0
    return 0
}
func ABTextFieldItem__init_10(this int64, p_canvas int64, p_visitor int64, p_label int64, p_value int64, p_maxSize int64, p_layout int64, p_altText int64, p_font int64, p_backgroundBasicColor int64, p_foregroundBasicColor int64) int64 {
    var l_canvas int64 = p_canvas
    _ = l_canvas
    var l_visitor int64 = p_visitor
    _ = l_visitor
    var l_label int64 = p_label
    _ = l_label
    var l_value int64 = p_value
    _ = l_value
    var l_maxSize int64 = p_maxSize
    _ = l_maxSize
    var l_layout int64 = p_layout
    _ = l_layout
    var l_altText int64 = p_altText
    _ = l_altText
    var l_font int64 = p_font
    _ = l_font
    var l_backgroundBasicColor int64 = p_backgroundBasicColor
    _ = l_backgroundBasicColor
    var l_foregroundBasicColor int64 = p_foregroundBasicColor
    _ = l_foregroundBasicColor
        ABTextItem__init_5(this, l_label, l_layout, l_altText, l_backgroundBasicColor, l_foregroundBasicColor)
        if (jexc != 0) {
    return 0
    }
        ABTextFieldItem__initFields(this)
        ABTextFieldItem__uset_font(this, l_font)
    return 0
    return 0
}
func ABTextFieldItem__new_10(p_canvas int64, p_visitor int64, p_label int64, p_value int64, p_maxSize int64, p_layout int64, p_altText int64, p_font int64, p_backgroundBasicColor int64, p_foregroundBasicColor int64) int64 {
    ABTextFieldItem__clinit()
    var this int64 = jnew(jcid_ABTextFieldItem, jsize_ABTextFieldItem)
    _ = this
    ABTextFieldItem__init_10(this, p_canvas, p_visitor, p_label, p_value, p_maxSize, p_layout, p_altText, p_font, p_backgroundBasicColor, p_foregroundBasicColor)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ABTextFieldItem__m_getLabel_0(this int64) int64 {
        return jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
    return 0
    return 0
}
func ABTextFieldItem__m_setLabel_1__pS(this int64, p_label int64) int64 {
    var l_label int64 = p_label
    _ = l_label
    return 0
    return 0
}
func ABTextFieldItem__m_getString_0(this int64) int64 {
        return jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
    return 0
    return 0
}
func ABTextFieldItem__m_setString_1__pS(this int64, p_string int64) int64 {
    var l_string int64 = p_string
    _ = l_string
    return 0
    return 0
}
func ABTextFieldItem__m_setFocus_1__pZ(this int64, p_state int64) int64 {
    var l_state int64 = p_state
    _ = l_state
    return 0
    return 0
}
func ABTextFieldItem__m_getFontHeight_0(this int64) int64 {
        return jm_getHeight_0(ABTextFieldItem__uget_font(this))
    return 0
    return 0
}
func ABTextFieldItem__m_setBackgroundBasicColorP_1__pO(this int64, p_basicColor int64) int64 {
    var l_basicColor int64 = p_basicColor
    _ = l_basicColor
    return 0
    return 0
}
func ABTextFieldItem__m_setForegroundBasicColorP_1__pO(this int64, p_basicColor int64) int64 {
    var l_basicColor int64 = p_basicColor
    _ = l_basicColor
    return 0
    return 0
}

