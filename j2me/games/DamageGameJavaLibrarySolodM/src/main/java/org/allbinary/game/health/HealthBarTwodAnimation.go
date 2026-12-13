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

// jclass HealthBarTwodAnimation extends HealthBarAnimation
var HealthBarTwodAnimation__sinit int64 = 0
func HealthBarTwodAnimation__clinit() int64 {
    if (HealthBarTwodAnimation__sinit != 0) {
        return 0
    }
    HealthBarTwodAnimation__sinit = 1
    HealthBarAnimation__clinit()
    return 0
    return 0
}
func HealthBarTwodAnimation__initFields(this int64) int64 {
    return 0
    return 0
}
func HealthBarTwodAnimation__init_2(this int64, p_layerInterface int64, p_location int64) int64 {
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
    var l_location int64 = p_location
    _ = l_location
        HealthBarAnimation__init_2(this, l_layerInterface, l_location)
        if (jexc != 0) {
    return 0
    }
        HealthBarTwodAnimation__initFields(this)
    return 0
    return 0
}
func HealthBarTwodAnimation__new_2(p_layerInterface int64, p_location int64) int64 {
    HealthBarTwodAnimation__clinit()
    var this int64 = jnew(jcid_HealthBarTwodAnimation, jsize_HealthBarTwodAnimation)
    _ = this
    HealthBarTwodAnimation__init_2(this, p_layerInterface, p_location)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func HealthBarTwodAnimation__m_paintXY_3__pOII(this int64, p_graphics int64, p_x int64, p_y int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        var l_ax int64 = jm_getX_0(jm_getViewPosition_0(HealthBarTwodAnimation__uget_allbinaryLayer(this)))
        _ = l_ax
        if (jexc != 0) {
    return 0
    }
        jm_setBasicColorP3_3__hOUU(HealthBarTwodAnimation__uget_basicSetColorUtil(this), l_graphics, HealthBarTwodAnimation__uget_basicColor(this), HealthBarTwodAnimation__uget_colorP(this))
        if (jexc != 0) {
    return 0
    }
        jm_fillRect_4__hIIUU(l_graphics, l_ax, ji(jm_getY_0(this) - 1), HealthBarTwodAnimation__uget_x2(this), HealthBarTwodAnimation__uget_thickness(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

