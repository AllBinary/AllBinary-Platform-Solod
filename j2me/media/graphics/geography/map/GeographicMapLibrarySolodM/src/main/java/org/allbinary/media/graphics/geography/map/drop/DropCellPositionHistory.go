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
// jpackage org.allbinary.media.graphics.geography.map.drop

// jclass DropCellPositionHistory extends Object
// jfield DropCellPositionHistory cellPositionFactory positionList layerList
var DropCellPositionHistory__sinit int64 = 0
var DropCellPositionHistory__sv_SINGLETON int64 = 0
func DropCellPositionHistory__sget_SINGLETON() int64 {
    DropCellPositionHistory__clinit()
    return DropCellPositionHistory__sv_SINGLETON
    return 0
}
func DropCellPositionHistory__sset_SINGLETON(v int64) int64 {
    DropCellPositionHistory__clinit()
    DropCellPositionHistory__sv_SINGLETON = v
    return v
    return 0
}
func DropCellPositionHistory__clinit() int64 {
    if (DropCellPositionHistory__sinit != 0) {
        return 0
    }
    DropCellPositionHistory__sinit = 1
    Object__clinit()
    DropCellPositionHistory__sv_SINGLETON = DropCellPositionHistory__new_0()
    return 0
    return 0
}
func DropCellPositionHistory__initFields(this int64) int64 {
    DropCellPositionHistory__uset_cellPositionFactory(this, CellPositionFactory__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    DropCellPositionHistory__uset_positionList(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    DropCellPositionHistory__uset_layerList(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func DropCellPositionHistory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return DropCellPositionHistory__initFields(this)
    return 0
}
func DropCellPositionHistory__new_0() int64 {
    DropCellPositionHistory__clinit()
    var this int64 = jnew(jcid_DropCellPositionHistory, jsize_DropCellPositionHistory)
    _ = this
    DropCellPositionHistory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func DropCellPositionHistory__s_getInstance_0() int64 {
    DropCellPositionHistory__clinit()
        return DropCellPositionHistory__sget_SINGLETON()
    return 0
    return 0
}
func DropCellPositionHistory__m_add_2__pOO(this int64, p_cellPosition int64, p_layerInterface int64) int64 {
    var l_cellPosition int64 = p_cellPosition
    _ = l_cellPosition
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
        jm_add_1__hO__xCellPosition(DropCellPositionHistory__uget_positionList(this), l_cellPosition)
        if (jexc != 0) {
    return 0
    }
        jm_add_1__hO__xAllBinaryLayer(DropCellPositionHistory__uget_layerList(this), l_layerInterface)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func DropCellPositionHistory__m_addAll_2__pOO(this int64, p_list int64, p_layerInterface int64) int64 {
    var l_list int64 = p_list
    _ = l_list
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
        {
            var l_index int64 = ji(jm_size_0(l_list) - 1)
        _ = l_index
            var jfirst_N69148 bool = true
_ = jfirst_N69148
            for {
                if (!jfirst_N69148) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N69148 = false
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
func DropCellPositionHistory__m_remove_1__pO(this int64, p_cellPosition int64) int64 {
    var l_cellPosition int64 = p_cellPosition
    _ = l_cellPosition
        var l_index int64 = jm_indexOf_1__hO__xCellPosition(DropCellPositionHistory__uget_positionList(this), l_cellPosition)
        _ = l_index
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_index >= 0)) {
            jm_removeAt_1__hI(DropCellPositionHistory__uget_positionList(this), l_index)
            if (jexc != 0) {
    return 0
    }
            jm_removeAt_1__hI(DropCellPositionHistory__uget_layerList(this), l_index)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func DropCellPositionHistory__m_removeAll_1__pO(this int64, p_layerInterface int64) int64 {
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
        var l_index int64 = 0
        _ = l_index
        for jt(jb(l_index != (-1))) {
            l_index = jm_indexOf_1__hO__xAllBinaryLayer(DropCellPositionHistory__uget_layerList(this), l_layerInterface)
            if (jexc != 0) {
    break
    }
            if jt(jb(l_index >= 0)) {
                jm_removeAt_1__hI(DropCellPositionHistory__uget_positionList(this), l_index)
                if (jexc != 0) {
    break
    }
                jm_removeAt_1__hI(DropCellPositionHistory__uget_layerList(this), l_index)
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
func DropCellPositionHistory__m_clear_0(this int64) int64 {
        jm_clear_0(DropCellPositionHistory__uget_positionList(this))
        if (jexc != 0) {
    return 0
    }
        jm_clear_0(DropCellPositionHistory__uget_layerList(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func DropCellPositionHistory__m_isCellPositionWithDrop_1__pO(this int64, p_cellPosition int64) int64 {
    var l_cellPosition int64 = p_cellPosition
    _ = l_cellPosition
        return jm_contains_1__hO__xCellPosition(DropCellPositionHistory__uget_positionList(this), l_cellPosition)
    return 0
    return 0
}
func DropCellPositionHistory__m_anyCellPositionWithDrop_1__pO(this int64, p_list int64) int64 {
    var l_list int64 = p_list
    _ = l_list
        {
            var l_index int64 = ji(jm_size_0(l_list) - 1)
        _ = l_index
            var jfirst_N69994 bool = true
_ = jfirst_N69994
            for {
                if (!jfirst_N69994) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N69994 = false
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
func DropCellPositionHistory__m_getCellPositionWithDrop_1__pO(this int64, p_list int64) int64 {
    var l_list int64 = p_list
    _ = l_list
        var l_cellPosition int64 = 0
        _ = l_cellPosition
        {
            var l_index int64 = ji(jm_size_0(l_list) - 1)
        _ = l_index
            var jfirst_N70245 bool = true
_ = jfirst_N70245
            for {
                if (!jfirst_N70245) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N70245 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            l_cellPosition = jm_get_1__hI(l_list, l_index)
            if (jexc != 0) {
    break
    }
            if jt(jm_isCellPositionWithDrop_1__hO__xCellPosition(this, l_cellPosition)) {
                return l_cellPosition
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return jgetf_NONE(DropCellPositionHistory__uget_cellPositionFactory(this))
    return 0
    return 0
}
func DropCellPositionHistory__m_getLayerInterface_1__pO(this int64, p_cellPosition int64) int64 {
    var l_cellPosition int64 = p_cellPosition
    _ = l_cellPosition
        var l_index int64 = jm_indexOf_1__hO__xCellPosition(DropCellPositionHistory__uget_positionList(this), l_cellPosition)
        _ = l_index
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_index >= 0)) {
            return jm_get_1__hI(DropCellPositionHistory__uget_layerList(this), l_index)
        } else {
            return AllBinaryLayer__sget_NULL_ALLBINARY_LAYER()
        }
    return 0
    return 0
}

