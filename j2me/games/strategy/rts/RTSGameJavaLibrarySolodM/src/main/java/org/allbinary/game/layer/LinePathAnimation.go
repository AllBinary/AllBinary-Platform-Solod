// 
// AllBinary Open License Version 1 
// Copyright (c) 2022 AllBinary 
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
// jpackage org.allbinary.game.layer

// jclass LinePathAnimation extends Object
var LinePathAnimation__sinit int64 = 0
var LinePathAnimation__sv_instance int64 = 0
func LinePathAnimation__sget_instance() int64 {
    LinePathAnimation__clinit()
    return LinePathAnimation__sv_instance
    return 0
}
func LinePathAnimation__sset_instance(v int64) int64 {
    LinePathAnimation__clinit()
    LinePathAnimation__sv_instance = v
    return v
    return 0
}
func LinePathAnimation__clinit() int64 {
    if (LinePathAnimation__sinit != 0) {
        return 0
    }
    LinePathAnimation__sinit = 1
    Object__clinit()
    LinePathAnimation__sv_instance = LinePathAnimation__new_0()
    return 0
    return 0
}
func LinePathAnimation__initFields(this int64) int64 {
    return 0
    return 0
}
func LinePathAnimation__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return LinePathAnimation__initFields(this)
    return 0
}
func LinePathAnimation__new_0() int64 {
    LinePathAnimation__clinit()
    var this int64 = jnew(jcid_LinePathAnimation, jsize_LinePathAnimation)
    _ = this
    LinePathAnimation__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func LinePathAnimation__s_getInstance_0() int64 {
    LinePathAnimation__clinit()
        return LinePathAnimation__sget_instance()
    return 0
    return 0
}
func LinePathAnimation__m_paint_4__pOOOO(this int64, p_graphics int64, p_point int64, p_nextPoint int64, p_tiledLayer int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_point int64 = p_point
    _ = l_point
    var l_nextPoint int64 = p_nextPoint
    _ = l_nextPoint
    var l_tiledLayer int64 = p_tiledLayer
    _ = l_tiledLayer
        jm_drawLine_4__hIIII(l_graphics, jm_getX_0(l_nextPoint), jm_getY_0(l_nextPoint), jm_getX_0(l_point), jm_getY_0(l_point))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

