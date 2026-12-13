// Generated Code Do Not Modify
// jpackage org.allbinary.graphics.font

// jclass FontDebugBase extends Object
// jfield FontDebugBase SET_FONT
var FontDebugBase__sinit int64 = 0
var FontDebugBase__sv_instanceBase int64 = 0
func FontDebugBase__sget_instanceBase() int64 {
    FontDebugBase__clinit()
    return FontDebugBase__sv_instanceBase
    return 0
}
func FontDebugBase__sset_instanceBase(v int64) int64 {
    FontDebugBase__clinit()
    FontDebugBase__sv_instanceBase = v
    return v
    return 0
}
func FontDebugBase__clinit() int64 {
    if (FontDebugBase__sinit != 0) {
        return 0
    }
    FontDebugBase__sinit = 1
    Object__clinit()
    FontDebugBase__sv_instanceBase = FontDebugBase__new_0()
    return 0
    return 0
}
func FontDebugBase__initFields(this int64) int64 {
    FontDebugBase__uset_SET_FONT(this, jr_literal(&jls_280ece6bc875, "setFont"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func FontDebugBase__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return FontDebugBase__initFields(this)
    return 0
}
func FontDebugBase__new_0() int64 {
    FontDebugBase__clinit()
    var this int64 = jnew(jcid_FontDebugBase, jsize_FontDebugBase)
    _ = this
    FontDebugBase__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func FontDebugBase__s_getInstance_0() int64 {
    FontDebugBase__clinit()
        return FontDebugBase__sget_instanceBase()
    return 0
    return 0
}
func FontDebugBase__m_debugMetrics_4__pODOO(this int64, p_currentFont int64, p_convertedTextSize int64, p_displayMetrics int64, p_stringBuffer int64) int64 {
    var l_currentFont int64 = p_currentFont
    _ = l_currentFont
    var l_convertedTextSize int64 = p_convertedTextSize
    _ = l_convertedTextSize
    var l_displayMetrics int64 = p_displayMetrics
    _ = l_displayMetrics
    var l_stringBuffer int64 = p_stringBuffer
    _ = l_stringBuffer
    return 0
    return 0
}
func FontDebugBase__m_debugDpi_2__pIO(this int64, p_densityDpi int64, p_stringBuffer int64) int64 {
    var l_densityDpi int64 = p_densityDpi
    _ = l_densityDpi
    var l_stringBuffer int64 = p_stringBuffer
    _ = l_stringBuffer
    return 0
    return 0
}
func FontDebugBase__m_debugDimension_4__pODIO(this int64, p_currentFont int64, p_convertedTextSize int64, p_longestDimensionTotalPixels int64, p_stringBuffer int64) int64 {
    var l_currentFont int64 = p_currentFont
    _ = l_currentFont
    var l_convertedTextSize int64 = p_convertedTextSize
    _ = l_convertedTextSize
    var l_longestDimensionTotalPixels int64 = p_longestDimensionTotalPixels
    _ = l_longestDimensionTotalPixels
    var l_stringBuffer int64 = p_stringBuffer
    _ = l_stringBuffer
    return 0
    return 0
}
var jls_280ece6bc875 int64 = 0

