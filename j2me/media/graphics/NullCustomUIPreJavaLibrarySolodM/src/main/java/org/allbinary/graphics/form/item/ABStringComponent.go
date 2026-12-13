// Generated Code Do Not Modify
// jpackage org.allbinary.graphics.form.item

// jclass ABStringComponent extends Object
var ABStringComponent__sinit int64 = 0
var ABStringComponent__sv_NULL_STRING_COMPONENT int64 = 0
func ABStringComponent__sget_NULL_STRING_COMPONENT() int64 {
    ABStringComponent__clinit()
    return ABStringComponent__sv_NULL_STRING_COMPONENT
    return 0
}
func ABStringComponent__sset_NULL_STRING_COMPONENT(v int64) int64 {
    ABStringComponent__clinit()
    ABStringComponent__sv_NULL_STRING_COMPONENT = v
    return v
    return 0
}
func ABStringComponent__clinit() int64 {
    if (ABStringComponent__sinit != 0) {
        return 0
    }
    ABStringComponent__sinit = 1
    Object__clinit()
    ABStringComponent__sv_NULL_STRING_COMPONENT = ABStringComponent__new_2(jgetf_BLACK(BasicColorFactory__s_getInstance_0()), jgetf_WHITE(BasicColorFactory__s_getInstance_0()))
    return 0
    return 0
}
func ABStringComponent__initFields(this int64) int64 {
    return 0
    return 0
}
func ABStringComponent__m_getBackgroundBasicColor_0(this int64) int64 {
        return jgetf_WHITE(BasicColorFactory__s_getInstance_0())
    return 0
    return 0
}
func ABStringComponent__init_2(this int64, p_backgroundBasicColor int64, p_foregroundBasicColor int64) int64 {
    var l_backgroundBasicColor int64 = p_backgroundBasicColor
    _ = l_backgroundBasicColor
    var l_foregroundBasicColor int64 = p_foregroundBasicColor
    _ = l_foregroundBasicColor
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    ABStringComponent__initFields(this)
    return 0
    return 0
}
func ABStringComponent__new_2(p_backgroundBasicColor int64, p_foregroundBasicColor int64) int64 {
    ABStringComponent__clinit()
    var this int64 = jnew(jcid_ABStringComponent, jsize_ABStringComponent)
    _ = this
    ABStringComponent__init_2(this, p_backgroundBasicColor, p_foregroundBasicColor)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ABStringComponent__m_getForegroundBasicColor_0(this int64) int64 {
        return jgetf_WHITE(BasicColorFactory__s_getInstance_0())
    return 0
    return 0
}
func ABStringComponent__m_setForegroundBasicColor_1__pO(this int64, p_foregroundBasicColor int64) int64 {
    var l_foregroundBasicColor int64 = p_foregroundBasicColor
    _ = l_foregroundBasicColor
    return 0
    return 0
}

