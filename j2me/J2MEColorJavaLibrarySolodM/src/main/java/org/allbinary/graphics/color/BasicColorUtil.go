//
// AllBinary Open License Version 1
// Copyright (c) 2011 AllBinary
// 
// By agreeing to this license you and any business entity you represent are
// legally bound to the AllBinary Open License Version 1 legal agreement.
// 
// You may obtain the AllBinary Open License Version 1 legal agreement from
// AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// 
// Created By: Travis Berthelot
//  
// Generated Code Do Not Modify
// jpackage org.allbinary.graphics.color

// jclass BasicColorUtil extends Object
// jfield BasicColorUtil ZERO_ARRAY ALPHA isAlpha ffOpaque
var BasicColorUtil__sinit int64 = 0
var BasicColorUtil__sv_instance int64 = 0
func BasicColorUtil__sget_instance() int64 {
    BasicColorUtil__clinit()
    return BasicColorUtil__sv_instance
    return 0
}
func BasicColorUtil__sset_instance(v int64) int64 {
    BasicColorUtil__clinit()
    BasicColorUtil__sv_instance = v
    return v
    return 0
}
func BasicColorUtil__clinit() int64 {
    if (BasicColorUtil__sinit != 0) {
        return 0
    }
    BasicColorUtil__sinit = 1
    Object__clinit()
    BasicColorUtil__sv_instance = BasicColorUtil__new_0()
    return 0
    return 0
}
func BasicColorUtil__initFields(this int64) int64 {
    BasicColorUtil__uset_ZERO_ARRAY(this, jr_newArray(0))
    if (jexc != 0) {
        return 0
    }
    BasicColorUtil__uset_ALPHA(this, ji(4278190080))
    if (jexc != 0) {
        return 0
    }
    BasicColorUtil__uset_isAlpha(this, 1)
    if (jexc != 0) {
        return 0
    }
    BasicColorUtil__uset_ffOpaque(this, 1)
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BasicColorUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return BasicColorUtil__initFields(this)
    return 0
}
func BasicColorUtil__new_0() int64 {
    BasicColorUtil__clinit()
    var this int64 = jnew(jcid_BasicColorUtil, jsize_BasicColorUtil)
    _ = this
    BasicColorUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicColorUtil__s_getInstance_0() int64 {
    BasicColorUtil__clinit()
        return BasicColorUtil__sget_instance()
    return 0
    return 0
}
func BasicColorUtil__m_getRGB_3__pIII(this int64, p_red int64, p_green int64, p_blue int64) int64 {
    var l_red int64 = p_red
    _ = l_red
    var l_green int64 = p_green
    _ = l_green
    var l_blue int64 = p_blue
    _ = l_blue
        var l_value int64 = 0
        _ = l_value
        if jt(BasicColorUtil__uget_isAlpha(this)) {
            if jt(BasicColorUtil__uget_ffOpaque(this)) {
                l_value = BasicColorUtil__uget_ALPHA(this)
            }
        }
        l_value = ((jishl(l_red, 16)) | l_value)
        l_value = ((jishl(l_green, 8)) | l_value)
        l_value = (l_blue | l_value)
        return l_value
    return 0
    return 0
}
func BasicColorUtil__m_getARGB_4__pIIII(this int64, p_alphaValue int64, p_r int64, p_g int64, p_b int64) int64 {
    var l_alphaValue int64 = p_alphaValue
    _ = l_alphaValue
    var l_r int64 = p_r
    _ = l_r
    var l_g int64 = p_g
    _ = l_g
    var l_b int64 = p_b
    _ = l_b
        return ji(ji(ji((((jishl(l_alphaValue, 24)) & BasicColorUtil__uget_ALPHA(this))) + (((jishl(l_r, 16)) & 16711680))) + (((jishl(l_g, 8)) & 65280))) + ((l_b & 255)))
    return 0
    return 0
}
func BasicColorUtil__m_get_2__pII(this int64, p_alphaValue int64, p_color int64) int64 {
    var l_alphaValue int64 = p_alphaValue
    _ = l_alphaValue
    var l_color int64 = p_color
    _ = l_color
        return ji((((jishl(l_alphaValue, 24)) & BasicColorUtil__uget_ALPHA(this))) + l_color)
    return 0
    return 0
}
func BasicColorUtil__m_invert_1__pI(this int64, p_color int64) int64 {
    var l_color int64 = p_color
    _ = l_color
        return ((ji(16777215 - l_color)) | BasicColorUtil__uget_ALPHA(this))
    return 0
    return 0
}

