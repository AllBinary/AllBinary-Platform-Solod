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
// jpackage org.allbinary.game.graphics.hud

// jclass HudGraphicsPosition extends Object
// jfield HudGraphicsPosition anchor point
var HudGraphicsPosition__sinit int64 = 0
var HudGraphicsPosition__sv_NULL_HUD_GRAPHICS_POSITION int64 = 0
func HudGraphicsPosition__sget_NULL_HUD_GRAPHICS_POSITION() int64 {
    HudGraphicsPosition__clinit()
    return HudGraphicsPosition__sv_NULL_HUD_GRAPHICS_POSITION
    return 0
}
func HudGraphicsPosition__sset_NULL_HUD_GRAPHICS_POSITION(v int64) int64 {
    HudGraphicsPosition__clinit()
    HudGraphicsPosition__sv_NULL_HUD_GRAPHICS_POSITION = v
    return v
    return 0
}
func HudGraphicsPosition__clinit() int64 {
    if (HudGraphicsPosition__sinit != 0) {
        return 0
    }
    HudGraphicsPosition__sinit = 1
    Object__clinit()
    HudGraphicsPosition__sv_NULL_HUD_GRAPHICS_POSITION = HudGraphicsPosition__new_2(jgetf_ZERO_ZERO(PointFactory__s_getInstance_0()), 9)
    return 0
    return 0
}
func HudGraphicsPosition__initFields(this int64) int64 {
    HudGraphicsPosition__uset_point(this, jgetf_ZERO_ZERO(PointFactory__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func HudGraphicsPosition__init_2(this int64, p_point int64, p_anchor int64) int64 {
    var l_point int64 = p_point
    _ = l_point
    var l_anchor int64 = p_anchor
    _ = l_anchor
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    HudGraphicsPosition__initFields(this)
        jm_setAnchor_1__hI(this, l_anchor)
        if (jexc != 0) {
    return 0
    }
        jm_setPoint_1__hO__xGPoint(this, l_point)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func HudGraphicsPosition__new_2(p_point int64, p_anchor int64) int64 {
    HudGraphicsPosition__clinit()
    var this int64 = jnew(jcid_HudGraphicsPosition, jsize_HudGraphicsPosition)
    _ = this
    HudGraphicsPosition__init_2(this, p_point, p_anchor)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func HudGraphicsPosition__m_getAnchor_0(this int64) int64 {
        return HudGraphicsPosition__uget_anchor(this)
    return 0
    return 0
}
func HudGraphicsPosition__m_setAnchor_1__pI(this int64, p_anchor int64) int64 {
    var l_anchor int64 = p_anchor
    _ = l_anchor
        HudGraphicsPosition__uset_anchor(this, l_anchor)
    return 0
    return 0
}
func HudGraphicsPosition__m_getPoint_0(this int64) int64 {
        return HudGraphicsPosition__uget_point(this)
    return 0
    return 0
}
func HudGraphicsPosition__m_setPoint_1__pO(this int64, p_point int64) int64 {
    var l_point int64 = p_point
    _ = l_point
        HudGraphicsPosition__uset_point(this, l_point)
    return 0
    return 0
}

