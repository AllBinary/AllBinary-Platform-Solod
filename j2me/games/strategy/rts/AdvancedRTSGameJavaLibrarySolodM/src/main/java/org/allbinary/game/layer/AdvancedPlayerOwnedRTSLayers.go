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
// jpackage org.allbinary.game.layer

// jclass AdvancedPlayerOwnedRTSLayers extends PlayerOwnedRTSLayers
// jfield AdvancedPlayerOwnedRTSLayers unitsList waypointsList buildingList baseList garrisonList houseList labList factoryList
var AdvancedPlayerOwnedRTSLayers__sinit int64 = 0
func AdvancedPlayerOwnedRTSLayers__clinit() int64 {
    if (AdvancedPlayerOwnedRTSLayers__sinit != 0) {
        return 0
    }
    AdvancedPlayerOwnedRTSLayers__sinit = 1
    PlayerOwnedRTSLayers__clinit()
    return 0
    return 0
}
func AdvancedPlayerOwnedRTSLayers__initFields(this int64) int64 {
    AdvancedPlayerOwnedRTSLayers__uset_unitsList(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    AdvancedPlayerOwnedRTSLayers__uset_waypointsList(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    AdvancedPlayerOwnedRTSLayers__uset_buildingList(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    AdvancedPlayerOwnedRTSLayers__uset_baseList(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    AdvancedPlayerOwnedRTSLayers__uset_garrisonList(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    AdvancedPlayerOwnedRTSLayers__uset_houseList(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    AdvancedPlayerOwnedRTSLayers__uset_labList(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    AdvancedPlayerOwnedRTSLayers__uset_factoryList(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func AdvancedPlayerOwnedRTSLayers__init_0(this int64) int64 {
    PlayerOwnedRTSLayers__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return AdvancedPlayerOwnedRTSLayers__initFields(this)
    return 0
}
func AdvancedPlayerOwnedRTSLayers__new_0() int64 {
    AdvancedPlayerOwnedRTSLayers__clinit()
    var this int64 = jnew(jcid_AdvancedPlayerOwnedRTSLayers, jsize_AdvancedPlayerOwnedRTSLayers)
    _ = this
    AdvancedPlayerOwnedRTSLayers__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AdvancedPlayerOwnedRTSLayers__m_addUnit_1__pO(this int64, p_rtsLayer int64) int64 {
    var l_rtsLayer int64 = p_rtsLayer
    _ = l_rtsLayer
        jm_add_1__hO__xRTSLayer(AdvancedPlayerOwnedRTSLayers__uget_unitsList(this), l_rtsLayer)
        if (jexc != 0) {
    return 0
    }
        jm_add_1__hO__xRTSLayer(AdvancedPlayerOwnedRTSLayers__uget_rtsLayerList(this), l_rtsLayer)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AdvancedPlayerOwnedRTSLayers__m_addWaypoint_1__pO(this int64, p_rtsLayer int64) int64 {
    var l_rtsLayer int64 = p_rtsLayer
    _ = l_rtsLayer
        jm_add_1__hO__xRTSLayer(AdvancedPlayerOwnedRTSLayers__uget_waypointsList(this), l_rtsLayer)
        if (jexc != 0) {
    return 0
    }
        jm_add_1__hO__xRTSLayer(AdvancedPlayerOwnedRTSLayers__uget_rtsLayerList(this), l_rtsLayer)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AdvancedPlayerOwnedRTSLayers__m_addBase_1__pO(this int64, p_rtsLayer int64) int64 {
    var l_rtsLayer int64 = p_rtsLayer
    _ = l_rtsLayer
        jm_add_1__hO__xRTSLayer(AdvancedPlayerOwnedRTSLayers__uget_baseList(this), l_rtsLayer)
        if (jexc != 0) {
    return 0
    }
        jm_add_1__hO__xRTSLayer(AdvancedPlayerOwnedRTSLayers__uget_buildingList(this), l_rtsLayer)
        if (jexc != 0) {
    return 0
    }
        jm_add_1__hO__xRTSLayer(AdvancedPlayerOwnedRTSLayers__uget_rtsLayerList(this), l_rtsLayer)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AdvancedPlayerOwnedRTSLayers__m_addGarrison_1__pO(this int64, p_rtsLayer int64) int64 {
    var l_rtsLayer int64 = p_rtsLayer
    _ = l_rtsLayer
        jm_add_1__hO__xRTSLayer(AdvancedPlayerOwnedRTSLayers__uget_garrisonList(this), l_rtsLayer)
        if (jexc != 0) {
    return 0
    }
        jm_add_1__hO__xRTSLayer(AdvancedPlayerOwnedRTSLayers__uget_buildingList(this), l_rtsLayer)
        if (jexc != 0) {
    return 0
    }
        jm_add_1__hO__xRTSLayer(AdvancedPlayerOwnedRTSLayers__uget_rtsLayerList(this), l_rtsLayer)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AdvancedPlayerOwnedRTSLayers__m_addHouse_1__pO(this int64, p_rtsLayer int64) int64 {
    var l_rtsLayer int64 = p_rtsLayer
    _ = l_rtsLayer
        jm_add_1__hO__xRTSLayer(AdvancedPlayerOwnedRTSLayers__uget_houseList(this), l_rtsLayer)
        if (jexc != 0) {
    return 0
    }
        jm_add_1__hO__xRTSLayer(AdvancedPlayerOwnedRTSLayers__uget_buildingList(this), l_rtsLayer)
        if (jexc != 0) {
    return 0
    }
        jm_add_1__hO__xRTSLayer(AdvancedPlayerOwnedRTSLayers__uget_rtsLayerList(this), l_rtsLayer)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AdvancedPlayerOwnedRTSLayers__m_addLab_1__pO(this int64, p_rtsLayer int64) int64 {
    var l_rtsLayer int64 = p_rtsLayer
    _ = l_rtsLayer
        jm_add_1__hO__xRTSLayer(AdvancedPlayerOwnedRTSLayers__uget_labList(this), l_rtsLayer)
        if (jexc != 0) {
    return 0
    }
        jm_add_1__hO__xRTSLayer(AdvancedPlayerOwnedRTSLayers__uget_buildingList(this), l_rtsLayer)
        if (jexc != 0) {
    return 0
    }
        jm_add_1__hO__xRTSLayer(AdvancedPlayerOwnedRTSLayers__uget_rtsLayerList(this), l_rtsLayer)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AdvancedPlayerOwnedRTSLayers__m_addFactory_1__pO(this int64, p_rtsLayer int64) int64 {
    var l_rtsLayer int64 = p_rtsLayer
    _ = l_rtsLayer
        jm_add_1__hO__xRTSLayer(AdvancedPlayerOwnedRTSLayers__uget_factoryList(this), l_rtsLayer)
        if (jexc != 0) {
    return 0
    }
        jm_add_1__hO__xRTSLayer(AdvancedPlayerOwnedRTSLayers__uget_buildingList(this), l_rtsLayer)
        if (jexc != 0) {
    return 0
    }
        jm_add_1__hO__xRTSLayer(AdvancedPlayerOwnedRTSLayers__uget_rtsLayerList(this), l_rtsLayer)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AdvancedPlayerOwnedRTSLayers__m_removeUnit_1__pO(this int64, p_gameLayer int64) int64 {
    var l_gameLayer int64 = p_gameLayer
    _ = l_gameLayer
        jm_remove_1__hO__xAllBinaryGameLayer(AdvancedPlayerOwnedRTSLayers__uget_unitsList(this), l_gameLayer)
        if (jexc != 0) {
    return 0
    }
        jm_remove_1__hO__xAllBinaryGameLayer(AdvancedPlayerOwnedRTSLayers__uget_rtsLayerList(this), l_gameLayer)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AdvancedPlayerOwnedRTSLayers__m_removeWaypoint_1__pO(this int64, p_gameLayer int64) int64 {
    var l_gameLayer int64 = p_gameLayer
    _ = l_gameLayer
        jm_remove_1__hO__xAllBinaryGameLayer(AdvancedPlayerOwnedRTSLayers__uget_waypointsList(this), l_gameLayer)
        if (jexc != 0) {
    return 0
    }
        jm_remove_1__hO__xAllBinaryGameLayer(AdvancedPlayerOwnedRTSLayers__uget_rtsLayerList(this), l_gameLayer)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AdvancedPlayerOwnedRTSLayers__m_getUnitsList_0(this int64) int64 {
        return AdvancedPlayerOwnedRTSLayers__uget_unitsList(this)
    return 0
    return 0
}
func AdvancedPlayerOwnedRTSLayers__m_getWaypointsList_0(this int64) int64 {
        return AdvancedPlayerOwnedRTSLayers__uget_waypointsList(this)
    return 0
    return 0
}
func AdvancedPlayerOwnedRTSLayers__m_getBaseList_0(this int64) int64 {
        return AdvancedPlayerOwnedRTSLayers__uget_baseList(this)
    return 0
    return 0
}
func AdvancedPlayerOwnedRTSLayers__m_getGarrisonList_0(this int64) int64 {
        return AdvancedPlayerOwnedRTSLayers__uget_garrisonList(this)
    return 0
    return 0
}
func AdvancedPlayerOwnedRTSLayers__m_getHouseList_0(this int64) int64 {
        return AdvancedPlayerOwnedRTSLayers__uget_houseList(this)
    return 0
    return 0
}
func AdvancedPlayerOwnedRTSLayers__m_getLabList_0(this int64) int64 {
        return AdvancedPlayerOwnedRTSLayers__uget_labList(this)
    return 0
    return 0
}
func AdvancedPlayerOwnedRTSLayers__m_getFactoryList_0(this int64) int64 {
        return AdvancedPlayerOwnedRTSLayers__uget_factoryList(this)
    return 0
    return 0
}
func AdvancedPlayerOwnedRTSLayers__m_getTotalBuildings_0(this int64) int64 {
        return ji(ji(ji(ji(jm_size_0(AdvancedPlayerOwnedRTSLayers__uget_baseList(this)) + jm_size_0(AdvancedPlayerOwnedRTSLayers__uget_garrisonList(this))) + jm_size_0(AdvancedPlayerOwnedRTSLayers__uget_houseList(this))) + jm_size_0(AdvancedPlayerOwnedRTSLayers__uget_labList(this))) + jm_size_0(AdvancedPlayerOwnedRTSLayers__uget_factoryList(this)))
    return 0
    return 0
}
func AdvancedPlayerOwnedRTSLayers__m_removeBuilding_1__pO(this int64, p_layerInterface int64) int64 {
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
        jm_add_1__hO__xAllBinaryGameLayer(AdvancedPlayerOwnedRTSLayers__uget_buildingList(this), l_layerInterface)
        if (jexc != 0) {
    return 0
    }
        if jt(jm_remove_1__hO__xAllBinaryGameLayer(jm_getBaseList_0(this), l_layerInterface)) {
            jm_remove_1__hO__xAllBinaryGameLayer(AdvancedPlayerOwnedRTSLayers__uget_rtsLayerList(this), l_layerInterface)
            if (jexc != 0) {
    return 0
    }
        } else if jt(jm_remove_1__hO__xAllBinaryGameLayer(jm_getFactoryList_0(this), l_layerInterface)) {
            jm_remove_1__hO__xAllBinaryGameLayer(AdvancedPlayerOwnedRTSLayers__uget_rtsLayerList(this), l_layerInterface)
            if (jexc != 0) {
    return 0
    }
        } else if jt(jm_remove_1__hO__xAllBinaryGameLayer(jm_getGarrisonList_0(this), l_layerInterface)) {
            jm_remove_1__hO__xAllBinaryGameLayer(AdvancedPlayerOwnedRTSLayers__uget_rtsLayerList(this), l_layerInterface)
            if (jexc != 0) {
    return 0
    }
        } else if jt(jm_remove_1__hO__xAllBinaryGameLayer(jm_getLabList_0(this), l_layerInterface)) {
            jm_remove_1__hO__xAllBinaryGameLayer(AdvancedPlayerOwnedRTSLayers__uget_rtsLayerList(this), l_layerInterface)
            if (jexc != 0) {
    return 0
    }
        } else if jt(jm_remove_1__hO__xAllBinaryGameLayer(jm_getHouseList_0(this), l_layerInterface)) {
            jm_remove_1__hO__xAllBinaryGameLayer(AdvancedPlayerOwnedRTSLayers__uget_rtsLayerList(this), l_layerInterface)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func AdvancedPlayerOwnedRTSLayers__m_toString_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, PlayerOwnedRTSLayers__m_toString_0(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_1e54a02963b8, " Bases: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_size_0(jm_getBaseList_0(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_39dd33471125, " Factory: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_size_0(jm_getFactoryList_0(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_f6c38dd2c9cd, " Garrison: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_size_0(jm_getGarrisonList_0(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_9382705a8774, " Labs: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_size_0(jm_getLabList_0(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_17ead96da658, " Houses: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_size_0(jm_getHouseList_0(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_b99bd9b5fada, " Waypoints: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_size_0(jm_getWaypointsList_0(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_443a72e89d5b, " Units: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_size_0(jm_getUnitsList_0(this)))
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
func AdvancedPlayerOwnedRTSLayers__m_getBuildingList_0(this int64) int64 {
        return AdvancedPlayerOwnedRTSLayers__uget_buildingList(this)
    return 0
    return 0
}
var jls_1e54a02963b8 int64 = 0
var jls_39dd33471125 int64 = 0
var jls_f6c38dd2c9cd int64 = 0
var jls_9382705a8774 int64 = 0
var jls_17ead96da658 int64 = 0
var jls_b99bd9b5fada int64 = 0
var jls_443a72e89d5b int64 = 0

