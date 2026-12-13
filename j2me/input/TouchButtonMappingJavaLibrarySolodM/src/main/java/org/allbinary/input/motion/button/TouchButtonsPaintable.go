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
// jpackage org.allbinary.input.motion.button

// jclass TouchButtonsPaintable extends Paintable
// jfield TouchButtonsPaintable foregroundBasicColor foregroundColor basicSetColorUtil touchButtonFactory
var TouchButtonsPaintable__sinit int64 = 0
func TouchButtonsPaintable__clinit() int64 {
    if (TouchButtonsPaintable__sinit != 0) {
        return 0
    }
    TouchButtonsPaintable__sinit = 1
    Paintable__clinit()
    return 0
    return 0
}
func TouchButtonsPaintable__initFields(this int64) int64 {
    TouchButtonsPaintable__uset_basicSetColorUtil(this, BasicColorSetUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    TouchButtonsPaintable__uset_touchButtonFactory(this, TouchButtonFactory__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func TouchButtonsPaintable__init_1(this int64, p_basicColor int64) int64 {
    var l_basicColor int64 = p_basicColor
    _ = l_basicColor
    Paintable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    TouchButtonsPaintable__initFields(this)
        TouchButtonsPaintable__uset_foregroundBasicColor(this, l_basicColor)
        TouchButtonsPaintable__uset_foregroundColor(this, jm_intValue_0(l_basicColor))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func TouchButtonsPaintable__new_1(p_basicColor int64) int64 {
    TouchButtonsPaintable__clinit()
    var this int64 = jnew(jcid_TouchButtonsPaintable, jsize_TouchButtonsPaintable)
    _ = this
    TouchButtonsPaintable__init_1(this, p_basicColor)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func TouchButtonsPaintable__m_paint_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        var l_list int64 = jm_getList_0(TouchButtonsPaintable__uget_touchButtonFactory(this))
        _ = l_list
        if (jexc != 0) {
    return 0
    }
        jm_setBasicColorP3_3__hOOI(TouchButtonsPaintable__uget_basicSetColorUtil(this), l_graphics, TouchButtonsPaintable__uget_foregroundBasicColor(this), TouchButtonsPaintable__uget_foregroundColor(this))
        if (jexc != 0) {
    return 0
    }
        var l_touchButton int64 = 0
        _ = l_touchButton
        {
            var l_index int64 = jm_size_0(l_list)
        _ = l_index
            var jfirst_N68955 bool = true
_ = jfirst_N68955
            for {
                jfirst_N68955 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            l_touchButton = jr_aget(jgetf_objectArray(l_list), l_index)
            if (jexc != 0) {
    break
    }
            jm_paint_1__hO__xGraphics(l_touchButton, l_graphics)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = jm_size_0(l_list)
        _ = l_index
            var jfirst_N69114 bool = true
_ = jfirst_N69114
            for {
                jfirst_N69114 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            l_touchButton = jr_aget(jgetf_objectArray(l_list), l_index)
            if (jexc != 0) {
    break
    }
            jm_paintHint_1__hO__xGraphics(l_touchButton, l_graphics)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

