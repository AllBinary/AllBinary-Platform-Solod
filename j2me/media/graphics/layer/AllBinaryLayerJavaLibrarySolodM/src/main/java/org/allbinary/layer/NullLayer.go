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
// jpackage org.allbinary.layer

// jclass NullLayer extends Layer
var NullLayer__sinit int64 = 0
var NullLayer__sv_instance int64 = 0
func NullLayer__sget_instance() int64 {
    NullLayer__clinit()
    return NullLayer__sv_instance
    return 0
}
func NullLayer__sset_instance(v int64) int64 {
    NullLayer__clinit()
    NullLayer__sv_instance = v
    return v
    return 0
}
func NullLayer__clinit() int64 {
    if (NullLayer__sinit != 0) {
        return 0
    }
    NullLayer__sinit = 1
    Layer__clinit()
    NullLayer__sv_instance = NullLayer__new_0()
    return 0
    return 0
}
func NullLayer__initFields(this int64) int64 {
    return 0
    return 0
}
func NullLayer__s_getInstance_0() int64 {
    NullLayer__clinit()
        return NullLayer__sget_instance()
    return 0
    return 0
}
func NullLayer__init_0(this int64) int64 {
        Layer__init_2(this, 0, 0)
        if (jexc != 0) {
    return 0
    }
        NullLayer__initFields(this)
    return 0
    return 0
}
func NullLayer__new_0() int64 {
    NullLayer__clinit()
    var this int64 = jnew(jcid_NullLayer, jsize_NullLayer)
    _ = this
    NullLayer__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func NullLayer__m_paint_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    return 0
    return 0
}

