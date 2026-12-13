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

// jclass RTSLayerCompositePaintable extends Paintable
// jfield RTSLayerCompositePaintable upgradeCost downGradeCost UPGRADE DOWNGRADE upgradableRTSLayerHudPaintable
var RTSLayerCompositePaintable__sinit int64 = 0
func RTSLayerCompositePaintable__clinit() int64 {
    if (RTSLayerCompositePaintable__sinit != 0) {
        return 0
    }
    RTSLayerCompositePaintable__sinit = 1
    Paintable__clinit()
    return 0
    return 0
}
func RTSLayerCompositePaintable__initFields(this int64) int64 {
    RTSLayerCompositePaintable__uset_upgradeCost(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    RTSLayerCompositePaintable__uset_downGradeCost(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    RTSLayerCompositePaintable__uset_UPGRADE(this, jr_literal(&jls_cc7625aa744f, "Up: $"))
    if (jexc != 0) {
        return 0
    }
    RTSLayerCompositePaintable__uset_DOWNGRADE(this, jr_literal(&jls_4cbbb1926115, "Down: $-"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func RTSLayerCompositePaintable__init_1(this int64, p_upgradableRTSLayerHudPaintable int64) int64 {
    var l_upgradableRTSLayerHudPaintable int64 = p_upgradableRTSLayerHudPaintable
    _ = l_upgradableRTSLayerHudPaintable
    Paintable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    RTSLayerCompositePaintable__initFields(this)
        RTSLayerCompositePaintable__uset_upgradableRTSLayerHudPaintable(this, l_upgradableRTSLayerHudPaintable)
    return 0
    return 0
}
func RTSLayerCompositePaintable__new_1(p_upgradableRTSLayerHudPaintable int64) int64 {
    RTSLayerCompositePaintable__clinit()
    var this int64 = jnew(jcid_RTSLayerCompositePaintable, jsize_RTSLayerCompositePaintable)
    _ = this
    RTSLayerCompositePaintable__init_1(this, p_upgradableRTSLayerHudPaintable)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func RTSLayerCompositePaintable__m_update_1__pO(this int64, p_rtsLayer int64) int64 {
    var l_rtsLayer int64 = p_rtsLayer
    _ = l_rtsLayer
        if jt(jm_isUpgradeable_0(l_rtsLayer)) {
            jm_setUpgradeCost_1__hS(this, jm_toString_0(jm_appendint_1__hU(jm_append_1__hS(StringMaker__new_0(), RTSLayerCompositePaintable__uget_UPGRADE(this)), ji(jm_getUpgradeCost_0(l_rtsLayer)))))
            if (jexc != 0) {
    return 0
    }
        } else {
            jm_setUpgradeCost_1__hS(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
            if (jexc != 0) {
    return 0
    }
        }
        if jt(jm_isDowngradeable_0(l_rtsLayer)) {
            jm_setDownGradeCost_1__hS(this, jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), RTSLayerCompositePaintable__uget_DOWNGRADE(this)), jm_getDowngradeCost_0(l_rtsLayer))))
            if (jexc != 0) {
    return 0
    }
        } else {
            jm_setDownGradeCost_1__hS(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func RTSLayerCompositePaintable__m_paint_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        jm_drawString_4__hOIII(l_graphics, jm_getDownGradeCost_0(this), jgetf_textX(RTSLayerCompositePaintable__uget_upgradableRTSLayerHudPaintable(this)), jgetf_costY1(RTSLayerCompositePaintable__uget_upgradableRTSLayerHudPaintable(this)), 0)
        if (jexc != 0) {
    return 0
    }
        jm_drawString_4__hOIII(l_graphics, jm_getUpgradeCost_0(this), jgetf_textX(RTSLayerCompositePaintable__uget_upgradableRTSLayerHudPaintable(this)), jgetf_costY(RTSLayerCompositePaintable__uget_upgradableRTSLayerHudPaintable(this)), 0)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RTSLayerCompositePaintable__m_setUpgradeCost_1__pS(this int64, p_upgradeCost int64) int64 {
    var l_upgradeCost int64 = p_upgradeCost
    _ = l_upgradeCost
        RTSLayerCompositePaintable__uset_upgradeCost(this, l_upgradeCost)
    return 0
    return 0
}
func RTSLayerCompositePaintable__m_getUpgradeCost_0(this int64) int64 {
        return RTSLayerCompositePaintable__uget_upgradeCost(this)
    return 0
    return 0
}
func RTSLayerCompositePaintable__m_setDownGradeCost_1__pS(this int64, p_downGradeCost int64) int64 {
    var l_downGradeCost int64 = p_downGradeCost
    _ = l_downGradeCost
        RTSLayerCompositePaintable__uset_downGradeCost(this, l_downGradeCost)
    return 0
    return 0
}
func RTSLayerCompositePaintable__m_getDownGradeCost_0(this int64) int64 {
        return RTSLayerCompositePaintable__uget_downGradeCost(this)
    return 0
    return 0
}
var jls_cc7625aa744f int64 = 0
var jls_4cbbb1926115 int64 = 0

