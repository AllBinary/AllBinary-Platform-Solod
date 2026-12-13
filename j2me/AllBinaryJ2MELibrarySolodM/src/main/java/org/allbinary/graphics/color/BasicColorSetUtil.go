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

// jclass BasicColorSetUtil extends Object
var BasicColorSetUtil__sinit int64 = 0
var BasicColorSetUtil__sv_instance int64 = 0
func BasicColorSetUtil__sget_instance() int64 {
    BasicColorSetUtil__clinit()
    return BasicColorSetUtil__sv_instance
    return 0
}
func BasicColorSetUtil__sset_instance(v int64) int64 {
    BasicColorSetUtil__clinit()
    BasicColorSetUtil__sv_instance = v
    return v
    return 0
}
func BasicColorSetUtil__clinit() int64 {
    if (BasicColorSetUtil__sinit != 0) {
        return 0
    }
    BasicColorSetUtil__sinit = 1
    Object__clinit()
    BasicColorSetUtil__sv_instance = BasicColorSetUtil__new_0()
    return 0
    return 0
}
func BasicColorSetUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func BasicColorSetUtil__s_getInstance_0() int64 {
    BasicColorSetUtil__clinit()
        return BasicColorSetUtil__sget_instance()
    return 0
    return 0
}
func BasicColorSetUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    BasicColorSetUtil__initFields(this)
    return 0
    return 0
}
func BasicColorSetUtil__new_0() int64 {
    BasicColorSetUtil__clinit()
    var this int64 = jnew(jcid_BasicColorSetUtil, jsize_BasicColorSetUtil)
    _ = this
    BasicColorSetUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicColorSetUtil__m_setBasicColorP_2__pOO(this int64, p_graphics int64, p_basicColor int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_basicColor int64 = p_basicColor
    _ = l_basicColor
        jm_setColor_1__hI(l_graphics, jm_intValue_0(l_basicColor))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicColorSetUtil__m_setBasicColorP3_3__pOOI(this int64, p_graphics int64, p_basicColor int64, p_value int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_basicColor int64 = p_basicColor
    _ = l_basicColor
    var l_value int64 = p_value
    _ = l_value
        jm_setColor_1__hI(l_graphics, l_value)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

