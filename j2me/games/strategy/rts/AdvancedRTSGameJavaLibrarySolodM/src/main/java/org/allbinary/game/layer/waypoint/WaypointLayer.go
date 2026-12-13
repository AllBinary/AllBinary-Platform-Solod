// 
// AllBinary Open License Version 1 
// Copyright (c) 2006 AllBinary 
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
// jpackage org.allbinary.game.layer.waypoint

// jclass WaypointLayer extends AdvancedRTSGameLayer
var WaypointLayer__sinit int64 = 0
func WaypointLayer__clinit() int64 {
    if (WaypointLayer__sinit != 0) {
        return 0
    }
    WaypointLayer__sinit = 1
    AdvancedRTSGameLayer__clinit()
    return 0
    return 0
}
func WaypointLayer__initFields(this int64) int64 {
    return 0
    return 0
}
func WaypointLayer__init_10(this int64, p_remoteInfo int64, p_parentLayer int64, p_groupInterface int64, p_rootName int64, p_name int64, p_animationInterfaceFactoryInterface int64, p_proceduralAnimationInterfaceFactoryInterface int64, p_rectangle int64, p_x int64, p_y int64) int64 {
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
        AdvancedRTSGameLayer__init_18(this, l_remoteInfo, l_parentLayer, AdvancedRTSProperties__s_createProperties_0(), l_groupInterface, l_rootName, l_name, Health__new_1(1000), NullRTSFormInputFactory__s_getInstance_0(), l_animationInterfaceFactoryInterface, l_animationInterfaceFactoryInterface, l_animationInterfaceFactoryInterface, l_animationInterfaceFactoryInterface, l_animationInterfaceFactoryInterface, l_proceduralAnimationInterfaceFactoryInterface, l_rectangle, l_x, l_y, TileLayerPositionIntoViewPosition__new_0())
        if (jexc != 0) {
    return 0
    }
        WaypointLayer__initFields(this)
        jm_setCollidableInferface_1__hO__xCollidableWaypointBehavior(this, CollidableWaypointBehavior__new_1(1))
        if (jexc != 0) {
    return 0
    }
        jm_setWaypoint_1__hO__xWaypoint(jm_getWaypointBehavior_0(this), Waypoint__new_2(this, AttackSound__s_getInstance_0()))
        if (jexc != 0) {
    return 0
    }
        jm_setAnimationInterface_1__hU(this, WaypointLayer__uget_indexedButShouldBeRotationAnimationInterface(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func WaypointLayer__new_10(p_remoteInfo int64, p_parentLayer int64, p_groupInterface int64, p_rootName int64, p_name int64, p_animationInterfaceFactoryInterface int64, p_proceduralAnimationInterfaceFactoryInterface int64, p_rectangle int64, p_x int64, p_y int64) int64 {
    WaypointLayer__clinit()
    var this int64 = jnew(jcid_WaypointLayer, jsize_WaypointLayer)
    _ = this
    WaypointLayer__init_10(this, p_remoteInfo, p_parentLayer, p_groupInterface, p_rootName, p_name, p_animationInterfaceFactoryInterface, p_proceduralAnimationInterfaceFactoryInterface, p_rectangle, p_x, p_y)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func WaypointLayer__m_construct_1__pO(this int64, p_rtsPlayerLayerInterface int64) int64 {
    var l_rtsPlayerLayerInterface int64 = p_rtsPlayerLayerInterface
    _ = l_rtsPlayerLayerInterface
        WaypointLayer__uset_percentCompleteP(this, 100)
        jm_initVisibility_1__hO__xRTSPlayerLayerInterface(this, l_rtsPlayerLayerInterface)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func WaypointLayer__m_paint_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        if jt(jm_isVisible_0(this)) {
            AdvancedRTSGameLayer__m_paint_1__hO__xGraphics(this, l_graphics)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func WaypointLayer__m_processTick_1__pO(this int64, p_allBinaryLayerManager int64) int64 {
    var l_allBinaryLayerManager int64 = p_allBinaryLayerManager
    _ = l_allBinaryLayerManager
        for {
            jm_nextFrame_0(WaypointLayer__uget_indexedButShouldBeRotationAnimationInterface(this))
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_put_4__hSOSU(WaypointLayer__uget_logUtil(this), jgetf_EXCEPTION(WaypointLayer__uget_commonStrings(this)), this, jr_literal(&jls_d8d1bb440a18, "processTick"), l_e)
            if (jexc != 0) {
    return 0
    }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func WaypointLayer__m_damage_2__pII(this int64, p_damage int64, p_damageType int64) int64 {
    var l_damage int64 = p_damage
    _ = l_damage
    var l_damageType int64 = p_damageType
    _ = l_damageType
    return 0
    return 0
}
func WaypointLayer__m_getDamage_1__pI(this int64, p_damageType int64) int64 {
    var l_damageType int64 = p_damageType
    _ = l_damageType
        return 0
    return 0
    return 0
}
func WaypointLayer__m_setDestroyed_1__pZ(this int64, p_destroyed int64) int64 {
    var l_destroyed int64 = p_destroyed
    _ = l_destroyed
        AdvancedRTSGameLayer__m_setDestroyed_1__hZ(this, l_destroyed)
        if (jexc != 0) {
    return 0
    }
        if jt(jm_isDestroyed_0(this)) {
            jm_removeLayer_1__hO(WaypointCellPositionHistory__s_getInstance_0(), this)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func WaypointLayer__m_getType_0(this int64) int64 {
        return WaypointLayer__s_getStaticType_0()
    return 0
    return 0
}
func WaypointLayer__s_getStaticType_0() int64 {
    WaypointLayer__clinit()
        return 4
    return 0
    return 0
}
func WaypointLayer__m_isSelfUpgradeable_0(this int64) int64 {
        return 0
    return 0
    return 0
}
var jls_d8d1bb440a18 int64 = 0

