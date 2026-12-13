// Generated Code Do Not Modify
// jpackage org.allbinary.graphics.form.item

// jclass CustomCustomItem extends ABCustomItem implements UpdateMyFontInterface
// jfield CustomCustomItem updateMyFontProcessor myFontProcessor
var CustomCustomItem__sinit int64 = 0
func CustomCustomItem__clinit() int64 {
    if (CustomCustomItem__sinit != 0) {
        return 0
    }
    CustomCustomItem__sinit = 1
    ABCustomItem__clinit()
    return 0
    return 0
}
func CustomCustomItem__initFields(this int64) int64 {
    CustomCustomItem__uset_updateMyFontProcessor(this, UpdateMyFontProcessor__new_1(this))
    if (jexc != 0) {
        return 0
    }
    CustomCustomItem__uset_myFontProcessor(this, CustomCustomItem__uget_updateMyFontProcessor(this))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func CustomCustomItem__init_3(this int64, p_label int64, p_backgroundBasicColor int64, p_foregroundBasicColor int64) int64 {
    var l_label int64 = p_label
    _ = l_label
    var l_backgroundBasicColor int64 = p_backgroundBasicColor
    _ = l_backgroundBasicColor
    var l_foregroundBasicColor int64 = p_foregroundBasicColor
    _ = l_foregroundBasicColor
        ABCustomItem__init_3(this, l_label, l_backgroundBasicColor, l_foregroundBasicColor)
        if (jexc != 0) {
    return 0
    }
        CustomCustomItem__initFields(this)
    return 0
    return 0
}
func CustomCustomItem__new_3(p_label int64, p_backgroundBasicColor int64, p_foregroundBasicColor int64) int64 {
    CustomCustomItem__clinit()
    var this int64 = jnew(jcid_CustomCustomItem, jsize_CustomCustomItem)
    _ = this
    CustomCustomItem__init_3(this, p_label, p_backgroundBasicColor, p_foregroundBasicColor)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CustomCustomItem__m_updateMeasurement_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    return 0
    return 0
}

