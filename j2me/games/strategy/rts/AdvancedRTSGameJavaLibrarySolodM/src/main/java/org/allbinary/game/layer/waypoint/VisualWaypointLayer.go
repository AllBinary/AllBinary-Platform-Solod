// 
// AllBinary Open License Version 1 
// Copyright (c) 2002 AllBinary 
//  
// By agreeing to this license you and any business entity you represent are 
// legally bound to the AllBinary Open License Version 1 legal agreement. 
//  
// You may obtain the AllBinary Open License Version 1 legal agreement from 
// AllBinary or the root directory of AllBinary's AllBinary Platform repository. 
//  
// Created By: Travis Berthelot  
// Generated Code Do Not Modify
// jpackage org.allbinary.game.layer.waypoint

// jclass VisualWaypointLayer extends WaypointLayer
var VisualWaypointLayer__sinit int64 = 0
func VisualWaypointLayer__clinit() int64 {
    if (VisualWaypointLayer__sinit != 0) {
        return 0
    }
    VisualWaypointLayer__sinit = 1
    WaypointLayer__clinit()
    return 0
    return 0
}
func VisualWaypointLayer__initFields(this int64) int64 {
    return 0
    return 0
}
func VisualWaypointLayer__init_10(this int64, p_remoteInfo int64, p_parentLayer int64, p_groupInterface int64, p_rootName int64, p_name int64, p_animationInterfaceFactoryInterface int64, p_proceduralAnimationInterfaceFactoryInterface int64, p_rectangle int64, p_x int64, p_y int64) int64 {
    var l_remoteInfo int64 = p_remoteInfo
    _ = l_remoteInfo
    var l_parentLayer int64 = p_parentLayer
    _ = l_parentLayer
    var l_groupInterface int64 = p_groupInterface
    _ = l_groupInterface
    var l_rootName int64 = p_rootName
    _ = l_rootName
    var l_name int64 = p_name
    _ = l_name
    var l_animationInterfaceFactoryInterface int64 = p_animationInterfaceFactoryInterface
    _ = l_animationInterfaceFactoryInterface
    var l_proceduralAnimationInterfaceFactoryInterface int64 = p_proceduralAnimationInterfaceFactoryInterface
    _ = l_proceduralAnimationInterfaceFactoryInterface
    var l_rectangle int64 = p_rectangle
    _ = l_rectangle
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        WaypointLayer__init_10(this, l_remoteInfo, l_parentLayer, l_groupInterface, l_rootName, l_name, l_animationInterfaceFactoryInterface, l_proceduralAnimationInterfaceFactoryInterface, l_rectangle, l_x, l_y)
        if (jexc != 0) {
    return 0
    }
        VisualWaypointLayer__initFields(this)
    return 0
    return 0
}
func VisualWaypointLayer__new_10(p_remoteInfo int64, p_parentLayer int64, p_groupInterface int64, p_rootName int64, p_name int64, p_animationInterfaceFactoryInterface int64, p_proceduralAnimationInterfaceFactoryInterface int64, p_rectangle int64, p_x int64, p_y int64) int64 {
    VisualWaypointLayer__clinit()
    var this int64 = jnew(jcid_VisualWaypointLayer, jsize_VisualWaypointLayer)
    _ = this
    VisualWaypointLayer__init_10(this, p_remoteInfo, p_parentLayer, p_groupInterface, p_rootName, p_name, p_animationInterfaceFactoryInterface, p_proceduralAnimationInterfaceFactoryInterface, p_rectangle, p_x, p_y)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func VisualWaypointLayer__m_createHudPaintable_0(this int64) int64 {
        var l_rtsLayerHudPaintable int64 = WaypointInfoHudPaintableSingleton__s_getInstance_0()
        _ = l_rtsLayerHudPaintable
        if (jexc != 0) {
    return 0
    }
        jm_setBasicColorP_1__hU(l_rtsLayerHudPaintable, jm_getForegroundBasicColor_0(VisualWaypointLayer__uget_allBinaryGameLayerManagerP(this)))
        if (jexc != 0) {
    return 0
    }
        jm_setRtsLayer_1__hO(l_rtsLayerHudPaintable, this)
        if (jexc != 0) {
    return 0
    }
        return l_rtsLayerHudPaintable
    return 0
    return 0
}
func VisualWaypointLayer__m_getHudPaintable_0(this int64) int64 {
        var l_rtsLayerHudPaintable int64 = WaypointInfoHudPaintableSingleton__s_getInstance_0()
        _ = l_rtsLayerHudPaintable
        if (jexc != 0) {
    return 0
    }
        return l_rtsLayerHudPaintable
    return 0
    return 0
}

