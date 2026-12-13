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

// jclass BasicColorFactory extends Object
// jfield BasicColorFactory NULL_COLOR TAN SKIN_PINK RED LIGHT_RED DARK_GREEN GREEN LIGHT_GREEN PURPLE BLUE LIGHT_BLUE VERY_LIGHT_BLUE PUCE AQUA YELLOW PINK BLACK GREY LIGHT_GREY DARK_GREY ORANGE BROWN WHITE TRANSPARENT_COLOR TRANSPARENT_GREY TRANSPARENT_BLACK TRANSPARENT_RED CLEAR_COLOR BORDER_COLOR
var BasicColorFactory__sinit int64 = 0
var BasicColorFactory__sv_instance int64 = 0
func BasicColorFactory__sget_instance() int64 {
    BasicColorFactory__clinit()
    return BasicColorFactory__sv_instance
    return 0
}
func BasicColorFactory__sset_instance(v int64) int64 {
    BasicColorFactory__clinit()
    BasicColorFactory__sv_instance = v
    return v
    return 0
}
func BasicColorFactory__clinit() int64 {
    if (BasicColorFactory__sinit != 0) {
        return 0
    }
    BasicColorFactory__sinit = 1
    Object__clinit()
    BasicColorFactory__sv_instance = BasicColorFactory__new_0()
    return 0
    return 0
}
func BasicColorFactory__initFields(this int64) int64 {
    BasicColorFactory__uset_NULL_COLOR(this, jm_createInstanceARGB_5__hIIIIS(this, 255, 255, 255, 255, jr_literal(&jls_2b99fbb8c3f1, "null color")))
    if (jexc != 0) {
        return 0
    }
    BasicColorFactory__uset_TAN(this, jm_createInstance_1__hI(this, 15325365))
    if (jexc != 0) {
        return 0
    }
    BasicColorFactory__uset_SKIN_PINK(this, jm_createInstance_1__hI(this, 16633550))
    if (jexc != 0) {
        return 0
    }
    BasicColorFactory__uset_RED(this, jm_createInstanceAN_3__hIIS(this, jgetf_ALPHA(BasicColorUtil__s_getInstance_0()), 16711680, jr_literal(&jls_ca4d8bad8f9e, "red")))
    if (jexc != 0) {
        return 0
    }
    BasicColorFactory__uset_LIGHT_RED(this, jm_createInstanceAN_3__hIIS(this, jgetf_ALPHA(BasicColorUtil__s_getInstance_0()), 16752800, jr_literal(&jls_e04daf78b4f0, "light red")))
    if (jexc != 0) {
        return 0
    }
    BasicColorFactory__uset_DARK_GREEN(this, jm_createInstance_1__hI(this, 65280))
    if (jexc != 0) {
        return 0
    }
    BasicColorFactory__uset_GREEN(this, jm_createInstanceAN_3__hIIS(this, jgetf_ALPHA(BasicColorUtil__s_getInstance_0()), 56576, jr_literal(&jls_7442274e5ea5, "green")))
    if (jexc != 0) {
        return 0
    }
    BasicColorFactory__uset_LIGHT_GREEN(this, jm_createInstance_1__hI(this, 30464))
    if (jexc != 0) {
        return 0
    }
    BasicColorFactory__uset_PURPLE(this, jm_createInstanceAN_3__hIIS(this, jgetf_ALPHA(BasicColorUtil__s_getInstance_0()), 4194368, jr_literal(&jls_4f4b8089345c, "purple")))
    if (jexc != 0) {
        return 0
    }
    BasicColorFactory__uset_BLUE(this, jm_createInstanceAN_3__hIIS(this, jgetf_ALPHA(BasicColorUtil__s_getInstance_0()), 255, jr_literal(&jls_256c07b74f54, "blue")))
    if (jexc != 0) {
        return 0
    }
    BasicColorFactory__uset_LIGHT_BLUE(this, jm_createInstance_1__hI(this, 43775))
    if (jexc != 0) {
        return 0
    }
    BasicColorFactory__uset_VERY_LIGHT_BLUE(this, jm_createInstance_1__hI(this, 51))
    if (jexc != 0) {
        return 0
    }
    BasicColorFactory__uset_PUCE(this, jm_createInstance_1__hI(this, 16711850))
    if (jexc != 0) {
        return 0
    }
    BasicColorFactory__uset_AQUA(this, jm_createInstance_1__hI(this, 65535))
    if (jexc != 0) {
        return 0
    }
    BasicColorFactory__uset_YELLOW(this, jm_createInstanceAN_3__hIIS(this, jgetf_ALPHA(BasicColorUtil__s_getInstance_0()), 16776960, jr_literal(&jls_359fe8a27423, "yellow")))
    if (jexc != 0) {
        return 0
    }
    BasicColorFactory__uset_PINK(this, jm_createInstance_1__hI(this, 16711935))
    if (jexc != 0) {
        return 0
    }
    BasicColorFactory__uset_BLACK(this, jm_createInstanceAN_3__hIIS(this, jgetf_ALPHA(BasicColorUtil__s_getInstance_0()), 0, jr_literal(&jls_f07685db57c6, "black")))
    if (jexc != 0) {
        return 0
    }
    BasicColorFactory__uset_GREY(this, jm_createInstanceAN_3__hIIS(this, jgetf_ALPHA(BasicColorUtil__s_getInstance_0()), 11184810, jr_literal(&jls_a43305a48ed6, "grey")))
    if (jexc != 0) {
        return 0
    }
    BasicColorFactory__uset_LIGHT_GREY(this, jm_createInstance_1__hI(this, 12632256))
    if (jexc != 0) {
        return 0
    }
    BasicColorFactory__uset_DARK_GREY(this, jm_createInstance_1__hI(this, 4210752))
    if (jexc != 0) {
        return 0
    }
    BasicColorFactory__uset_ORANGE(this, jm_createInstance_1__hI(this, 14710552))
    if (jexc != 0) {
        return 0
    }
    BasicColorFactory__uset_BROWN(this, jm_createInstance_1__hI(this, 9792256))
    if (jexc != 0) {
        return 0
    }
    BasicColorFactory__uset_WHITE(this, jm_createInstance_1__hI(this, 16777215))
    if (jexc != 0) {
        return 0
    }
    BasicColorFactory__uset_TRANSPARENT_COLOR(this, jm_createInstanceAN_3__hIIS(this, 0, 0, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    BasicColorFactory__uset_TRANSPARENT_GREY(this, jm_createInstanceAN_3__hIIS(this, 1375731712, 15527148, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    BasicColorFactory__uset_TRANSPARENT_BLACK(this, jm_createInstanceAN_3__hIIS(this, 1375731712, 0, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    BasicColorFactory__uset_TRANSPARENT_RED(this, jm_createInstanceAN_3__hIIS(this, 1375731712, 16711680, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    BasicColorFactory__uset_CLEAR_COLOR(this, BasicColorFactory__uget_BLACK(this))
    if (jexc != 0) {
        return 0
    }
    BasicColorFactory__uset_BORDER_COLOR(this, BasicColorFactory__uget_WHITE(this))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BasicColorFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return BasicColorFactory__initFields(this)
    return 0
}
func BasicColorFactory__new_0() int64 {
    BasicColorFactory__clinit()
    var this int64 = jnew(jcid_BasicColorFactory, jsize_BasicColorFactory)
    _ = this
    BasicColorFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicColorFactory__s_getInstance_0() int64 {
    BasicColorFactory__clinit()
        return BasicColorFactory__sget_instance()
    return 0
    return 0
}
func BasicColorFactory__m_createInstance_1__pI(this int64, p_value int64) int64 {
    var l_value int64 = p_value
    _ = l_value
        return BasicColor__new_3(jgetf_ALPHA(BasicColorUtil__s_getInstance_0()), l_value, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
    return 0
    return 0
}
func BasicColorFactory__m_createInstanceA_2__pII(this int64, p_alphaValue int64, p_value int64) int64 {
    var l_alphaValue int64 = p_alphaValue
    _ = l_alphaValue
    var l_value int64 = p_value
    _ = l_value
        return BasicColor__new_3(l_alphaValue, l_value, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
    return 0
    return 0
}
func BasicColorFactory__m_createInstanceAN_3__pIIS(this int64, p_alphaValue int64, p_value int64, p_name int64) int64 {
    var l_alphaValue int64 = p_alphaValue
    _ = l_alphaValue
    var l_value int64 = p_value
    _ = l_value
    var l_name int64 = p_name
    _ = l_name
        return BasicColor__new_3(l_alphaValue, l_value, l_name)
    return 0
    return 0
}
func BasicColorFactory__m_createInstanceARGB_5__pIIIIS(this int64, p_alphaValue int64, p_r int64, p_g int64, p_b int64, p_name int64) int64 {
    var l_alphaValue int64 = p_alphaValue
    _ = l_alphaValue
    var l_r int64 = p_r
    _ = l_r
    var l_g int64 = p_g
    _ = l_g
    var l_b int64 = p_b
    _ = l_b
    var l_name int64 = p_name
    _ = l_name
        var l_ALPHA_MASK int64 = ji(4278190080)
        _ = l_ALPHA_MASK
        return BasicColor__new_3(l_alphaValue, ji(ji(ji((((jishl(l_alphaValue, 24)) & l_ALPHA_MASK)) + (((jishl(l_r, 16)) & 16711680))) + (((jishl(l_g, 8)) & 65280))) + ((l_b & 255))), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
    return 0
    return 0
}
var jls_2b99fbb8c3f1 int64 = 0
var jls_ca4d8bad8f9e int64 = 0
var jls_e04daf78b4f0 int64 = 0
var jls_7442274e5ea5 int64 = 0
var jls_4f4b8089345c int64 = 0
var jls_256c07b74f54 int64 = 0
var jls_359fe8a27423 int64 = 0
var jls_f07685db57c6 int64 = 0
var jls_a43305a48ed6 int64 = 0

