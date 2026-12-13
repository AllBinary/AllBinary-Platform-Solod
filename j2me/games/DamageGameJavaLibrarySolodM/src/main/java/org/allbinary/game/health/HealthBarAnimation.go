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
// jpackage org.allbinary.game.health

// jclass HealthBarAnimation extends Animation
// jfield HealthBarAnimation basicColorFactory x2 thickness location allbinaryLayer
var HealthBarAnimation__sinit int64 = 0
func HealthBarAnimation__clinit() int64 {
    if (HealthBarAnimation__sinit != 0) {
        return 0
    }
    HealthBarAnimation__sinit = 1
    Animation__clinit()
    return 0
    return 0
}
func HealthBarAnimation__initFields(this int64) int64 {
    HealthBarAnimation__uset_basicColorFactory(this, BasicColorFactory__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func HealthBarAnimation__init_2(this int64, p_layerInterface int64, p_location int64) int64 {
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
    var l_location int64 = p_location
    _ = l_location
    Animation__init_0(this)
    if (jexc != 0) {
        return 0
    }
    HealthBarAnimation__initFields(this)
        HealthBarAnimation__uset_allbinaryLayer(this, l_layerInterface)
        HealthBarAnimation__uset_location(this, l_location)
        var l_basicHudFactory int64 = BasicHudFactory__s_getInstance_0()
        _ = l_basicHudFactory
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jt(jb(HealthBarAnimation__uget_location(this) != jgetf_TOPLEFT(l_basicHudFactory))) && jt(jb(HealthBarAnimation__uget_location(this) != jgetf_BOTTOMLEFT(l_basicHudFactory))))) {
            jthrow(Exception__new_1(jr_literal(&jls_7c123dc69c37, "Location Not Valid")))
            if (jexc != 0) {
    return 0
    }
        }
        if jt(jb(jm_getWidth_0(l_layerInterface) > 40)) {
            HealthBarAnimation__uset_thickness(this, 3)
        } else if jt(jb(jm_getWidth_0(l_layerInterface) > 20)) {
            HealthBarAnimation__uset_thickness(this, 2)
        } else {
            HealthBarAnimation__uset_thickness(this, 1)
        }
    return 0
    return 0
}
func HealthBarAnimation__new_2(p_layerInterface int64, p_location int64) int64 {
    HealthBarAnimation__clinit()
    var this int64 = jnew(jcid_HealthBarAnimation, jsize_HealthBarAnimation)
    _ = this
    HealthBarAnimation__init_2(this, p_layerInterface, p_location)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func HealthBarAnimation__m_onHealthChange_1__pI(this int64, p_newX2 int64) int64 {
    var l_newX2 int64 = p_newX2
    _ = l_newX2
        HealthBarAnimation__uset_x2(this, l_newX2)
        var l_quarter int64 = (jishr(jm_getWidth_0(HealthBarAnimation__uget_allbinaryLayer(this)), 2))
        _ = l_quarter
        if (jexc != 0) {
    return 0
    }
        if jt(jb(HealthBarAnimation__uget_x2(this) > ji(l_quarter * 3))) {
            HealthBarAnimation__uset_basicColor(this, jgetf_GREEN(HealthBarAnimation__uget_basicColorFactory(this)))
            HealthBarAnimation__uset_colorP(this, jm_intValue_0(HealthBarAnimation__uget_basicColor(this)))
            if (jexc != 0) {
    return 0
    }
        } else if jt(jb(HealthBarAnimation__uget_x2(this) > ji(l_quarter * 2))) {
            HealthBarAnimation__uset_basicColor(this, jgetf_YELLOW(HealthBarAnimation__uget_basicColorFactory(this)))
            HealthBarAnimation__uset_colorP(this, jm_intValue_0(HealthBarAnimation__uget_basicColor(this)))
            if (jexc != 0) {
    return 0
    }
        } else if jt(jb(HealthBarAnimation__uget_x2(this) > l_quarter)) {
            HealthBarAnimation__uset_basicColor(this, jgetf_ORANGE(HealthBarAnimation__uget_basicColorFactory(this)))
            HealthBarAnimation__uset_colorP(this, jm_intValue_0(HealthBarAnimation__uget_basicColor(this)))
            if (jexc != 0) {
    return 0
    }
        } else {
            HealthBarAnimation__uset_basicColor(this, jgetf_RED(HealthBarAnimation__uget_basicColorFactory(this)))
            HealthBarAnimation__uset_colorP(this, jm_intValue_0(HealthBarAnimation__uget_basicColor(this)))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func HealthBarAnimation__m_getY_0(this int64) int64 {
        var l_basicHudFactory int64 = BasicHudFactory__s_getInstance_0()
        _ = l_basicHudFactory
        if (jexc != 0) {
    return 0
    }
        if jt(jb(HealthBarAnimation__uget_location(this) == jgetf_TOPLEFT(l_basicHudFactory))) {
            return ji(jm_getY_0(jm_getViewPosition_0(HealthBarAnimation__uget_allbinaryLayer(this))) - 4)
        } else if jt(jb(HealthBarAnimation__uget_location(this) == jgetf_BOTTOMLEFT(l_basicHudFactory))) {
            return ji(jm_getY2_0(jm_getViewPosition_0(HealthBarAnimation__uget_allbinaryLayer(this))) + 4)
        }
        return (-1)
    return 0
    return 0
}
var jls_7c123dc69c37 int64 = 0

