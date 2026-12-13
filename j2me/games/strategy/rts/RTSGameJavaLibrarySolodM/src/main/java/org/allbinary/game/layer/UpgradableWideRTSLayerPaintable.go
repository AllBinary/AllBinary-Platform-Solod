// 
// AllBinary Open License Version 1 
// Copyright (c) 2003 AllBinary 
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

// jclass UpgradableWideRTSLayerPaintable extends RTSLayerCompositePaintable
// jfield UpgradableWideRTSLayerPaintable cost
var UpgradableWideRTSLayerPaintable__sinit int64 = 0
func UpgradableWideRTSLayerPaintable__clinit() int64 {
    if (UpgradableWideRTSLayerPaintable__sinit != 0) {
        return 0
    }
    UpgradableWideRTSLayerPaintable__sinit = 1
    RTSLayerCompositePaintable__clinit()
    return 0
    return 0
}
func UpgradableWideRTSLayerPaintable__initFields(this int64) int64 {
    UpgradableWideRTSLayerPaintable__uset_cost(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func UpgradableWideRTSLayerPaintable__init_1(this int64, p_upgradableRTSLayerHudPaintable int64) int64 {
    var l_upgradableRTSLayerHudPaintable int64 = p_upgradableRTSLayerHudPaintable
    _ = l_upgradableRTSLayerHudPaintable
        RTSLayerCompositePaintable__init_1(this, l_upgradableRTSLayerHudPaintable)
        if (jexc != 0) {
    return 0
    }
        UpgradableWideRTSLayerPaintable__initFields(this)
    return 0
    return 0
}
func UpgradableWideRTSLayerPaintable__new_1(p_upgradableRTSLayerHudPaintable int64) int64 {
    UpgradableWideRTSLayerPaintable__clinit()
    var this int64 = jnew(jcid_UpgradableWideRTSLayerPaintable, jsize_UpgradableWideRTSLayerPaintable)
    _ = this
    UpgradableWideRTSLayerPaintable__init_1(this, p_upgradableRTSLayerHudPaintable)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func UpgradableWideRTSLayerPaintable__m_update_1__pO(this int64, p_rtsLayer int64) int64 {
    var l_rtsLayer int64 = p_rtsLayer
    _ = l_rtsLayer
        RTSLayerCompositePaintable__m_update_1__hO__xRTSLayer(this, l_rtsLayer)
        if (jexc != 0) {
    return 0
    }
        jm_setCost_1__hS(this, jm_toString_0(jm_append_1__hU(jm_append_1__hS(jm_append_1__hU(StringMaker__new_0(), jm_getUpgradeCost_0(this)), jgetf_SPACE(CommonSeps__s_getInstance_0())), jm_getDownGradeCost_0(this))))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func UpgradableWideRTSLayerPaintable__m_paint_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        jm_drawString_4__hOIII(l_graphics, jm_getCost_0(this), jgetf_textX(UpgradableWideRTSLayerPaintable__uget_upgradableRTSLayerHudPaintable(this)), jgetf_costY(UpgradableWideRTSLayerPaintable__uget_upgradableRTSLayerHudPaintable(this)), 0)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func UpgradableWideRTSLayerPaintable__m_setCost_1__pS(this int64, p_cost int64) int64 {
    var l_cost int64 = p_cost
    _ = l_cost
        UpgradableWideRTSLayerPaintable__uset_cost(this, l_cost)
    return 0
    return 0
}
func UpgradableWideRTSLayerPaintable__m_getCost_0(this int64) int64 {
        return UpgradableWideRTSLayerPaintable__uget_cost(this)
    return 0
    return 0
}

