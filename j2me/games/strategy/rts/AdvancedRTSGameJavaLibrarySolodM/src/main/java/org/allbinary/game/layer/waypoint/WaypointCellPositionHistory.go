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

// jclass WaypointCellPositionHistory extends Object
// jfield WaypointCellPositionHistory positionList layerList
var WaypointCellPositionHistory__sinit int64 = 0
var WaypointCellPositionHistory__sv_SINGLETON int64 = 0
func WaypointCellPositionHistory__sget_SINGLETON() int64 {
    WaypointCellPositionHistory__clinit()
    return WaypointCellPositionHistory__sv_SINGLETON
    return 0
}
func WaypointCellPositionHistory__sset_SINGLETON(v int64) int64 {
    WaypointCellPositionHistory__clinit()
    WaypointCellPositionHistory__sv_SINGLETON = v
    return v
    return 0
}
func WaypointCellPositionHistory__clinit() int64 {
    if (WaypointCellPositionHistory__sinit != 0) {
        return 0
    }
    WaypointCellPositionHistory__sinit = 1
    Object__clinit()
    WaypointCellPositionHistory__sv_SINGLETON = WaypointCellPositionHistory__new_0()
    return 0
    return 0
}
func WaypointCellPositionHistory__initFields(this int64) int64 {
    WaypointCellPositionHistory__uset_positionList(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    WaypointCellPositionHistory__uset_layerList(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func WaypointCellPositionHistory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return WaypointCellPositionHistory__initFields(this)
    return 0
}
func WaypointCellPositionHistory__new_0() int64 {
    WaypointCellPositionHistory__clinit()
    var this int64 = jnew(jcid_WaypointCellPositionHistory, jsize_WaypointCellPositionHistory)
    _ = this
    WaypointCellPositionHistory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func WaypointCellPositionHistory__s_getInstance_0() int64 {
    WaypointCellPositionHistory__clinit()
        return WaypointCellPositionHistory__sget_SINGLETON()
    return 0
    return 0
}
func WaypointCellPositionHistory__m_add_2__pOO(this int64, p_cellPosition int64, p_layerInterface int64) int64 {
    var l_cellPosition int64 = p_cellPosition
    _ = l_cellPosition
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
        jm_add_1__hO__xCellPosition(WaypointCellPositionHistory__uget_positionList(this), l_cellPosition)
        if (jexc != 0) {
    return 0
    }
        jm_add_1__hO__xAllBinaryLayer(WaypointCellPositionHistory__uget_layerList(this), l_layerInterface)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func WaypointCellPositionHistory__m_addList_2__pOO(this int64, p_list int64, p_layerInterface int64) int64 {
    var l_list int64 = p_list
    _ = l_list
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
        {
            var l_index int64 = ji(jm_size_0(l_list) - 1)
        _ = l_index
            var jfirst_N68961 bool = true
_ = jfirst_N68961
            for {
                if (!jfirst_N68961) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N68961 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            jm_add_2__hOO__xCellPosition_AllBinaryLayer(this, jm_get_1__hI(l_list, l_index), l_layerInterface)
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
func WaypointCellPositionHistory__m_remove_1__pO(this int64, p_cellPosition int64) int64 {
    var l_cellPosition int64 = p_cellPosition
    _ = l_cellPosition
        var l_index int64 = jm_indexOf_1__hO__xCellPosition(WaypointCellPositionHistory__uget_positionList(this), l_cellPosition)
        _ = l_index
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_index >= 0)) {
            jm_removeAt_1__hI(WaypointCellPositionHistory__uget_positionList(this), l_index)
            if (jexc != 0) {
    return 0
    }
            jm_removeAt_1__hI(WaypointCellPositionHistory__uget_layerList(this), l_index)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func WaypointCellPositionHistory__m_removeLayer_1__pO(this int64, p_layerInterface int64) int64 {
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
        var l_index int64 = 0
        _ = l_index
        for jt(jb(l_index != (-1))) {
            l_index = jm_indexOf_1__hO__xAllBinaryLayer(WaypointCellPositionHistory__uget_layerList(this), l_layerInterface)
            if (jexc != 0) {
    break
    }
            if jt(jb(l_index >= 0)) {
                jm_removeAt_1__hI(WaypointCellPositionHistory__uget_positionList(this), l_index)
                if (jexc != 0) {
    break
    }
                jm_removeAt_1__hI(WaypointCellPositionHistory__uget_layerList(this), l_index)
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
func WaypointCellPositionHistory__m_clear_0(this int64) int64 {
        jm_clear_0(WaypointCellPositionHistory__uget_positionList(this))
        if (jexc != 0) {
    return 0
    }
        jm_clear_0(WaypointCellPositionHistory__uget_layerList(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func WaypointCellPositionHistory__m_isCellPositionWithDrop_1__pO(this int64, p_cellPosition int64) int64 {
    var l_cellPosition int64 = p_cellPosition
    _ = l_cellPosition
        return jm_contains_1__hO__xCellPosition(WaypointCellPositionHistory__uget_positionList(this), l_cellPosition)
    return 0
    return 0
}
func WaypointCellPositionHistory__m_anyCellPositionWithDrop_1__pO(this int64, p_list int64) int64 {
    var l_list int64 = p_list
    _ = l_list
        {
            var l_index int64 = ji(jm_size_0(l_list) - 1)
        _ = l_index
            var jfirst_N69772 bool = true
_ = jfirst_N69772
            for {
                if (!jfirst_N69772) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N69772 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            if jt(jm_isCellPositionWithDrop_1__hO__xCellPosition(this, jm_get_1__hI(l_list, l_index))) {
                return 1
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return 0
    return 0
    return 0
}
func WaypointCellPositionHistory__m_getLayerInterface_1__pO(this int64, p_cellPosition int64) int64 {
    var l_cellPosition int64 = p_cellPosition
    _ = l_cellPosition
        var l_index int64 = jm_indexOf_1__hO__xCellPosition(WaypointCellPositionHistory__uget_positionList(this), l_cellPosition)
        _ = l_index
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_index >= 0)) {
            return jm_get_1__hI(WaypointCellPositionHistory__uget_layerList(this), l_index)
        } else {
            return AllBinaryLayer__sget_NULL_ALLBINARY_LAYER()
        }
    return 0
    return 0
}

