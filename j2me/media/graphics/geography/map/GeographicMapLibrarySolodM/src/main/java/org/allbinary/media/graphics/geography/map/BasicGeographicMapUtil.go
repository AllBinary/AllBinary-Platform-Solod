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
// jpackage org.allbinary.media.graphics.geography.map

// jclass BasicGeographicMapUtil extends Object
// jfield BasicGeographicMapUtil logUtil
var BasicGeographicMapUtil__sinit int64 = 0
var BasicGeographicMapUtil__sv_instance int64 = 0
func BasicGeographicMapUtil__sget_instance() int64 {
    BasicGeographicMapUtil__clinit()
    return BasicGeographicMapUtil__sv_instance
    return 0
}
func BasicGeographicMapUtil__sset_instance(v int64) int64 {
    BasicGeographicMapUtil__clinit()
    BasicGeographicMapUtil__sv_instance = v
    return v
    return 0
}
func BasicGeographicMapUtil__clinit() int64 {
    if (BasicGeographicMapUtil__sinit != 0) {
        return 0
    }
    BasicGeographicMapUtil__sinit = 1
    Object__clinit()
    BasicGeographicMapUtil__sv_instance = BasicGeographicMapUtil__new_0()
    return 0
    return 0
}
func BasicGeographicMapUtil__initFields(this int64) int64 {
    BasicGeographicMapUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BasicGeographicMapUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return BasicGeographicMapUtil__initFields(this)
    return 0
}
func BasicGeographicMapUtil__new_0() int64 {
    BasicGeographicMapUtil__clinit()
    var this int64 = jnew(jcid_BasicGeographicMapUtil, jsize_BasicGeographicMapUtil)
    _ = this
    BasicGeographicMapUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicGeographicMapUtil__s_getInstance_0() int64 {
    BasicGeographicMapUtil__clinit()
        return BasicGeographicMapUtil__sget_instance()
    return 0
    return 0
}
func BasicGeographicMapUtil__m_getBorderingRow_2__pIO(this int64, p_direction int64, p_oldGeographicMapCellPosition int64) int64 {
    var l_direction int64 = p_direction
    _ = l_direction
    var l_oldGeographicMapCellPosition int64 = p_oldGeographicMapCellPosition
    _ = l_oldGeographicMapCellPosition
        var l_LOCATION_CHANGE int64 = 1
        _ = l_LOCATION_CHANGE
        var jcont_N69721 bool = false
_ = jcont_N69721
        for {
            var jswitch_N69721 int64 = l_direction
_ = jswitch_N69721
            if (jswitch_N69721 == 0) {
                return jm_getRow_0(l_oldGeographicMapCellPosition)
            } else if (jswitch_N69721 == 1) {
                return jm_getRow_0(l_oldGeographicMapCellPosition)
            } else if (jswitch_N69721 == 2) {
                return ji(jm_getRow_0(l_oldGeographicMapCellPosition) + l_LOCATION_CHANGE)
            } else if (jswitch_N69721 == 3) {
                return ji(jm_getRow_0(l_oldGeographicMapCellPosition) - l_LOCATION_CHANGE)
            } else {
                jthrow(Exception__new_1(jr_literal(&jls_85dcecf8f8d1, "Only Four Directions")))
                if (jexc != 0) {
    break
    }
            }
            break
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicGeographicMapUtil__m_getBorderingColumn_2__pIO(this int64, p_direction int64, p_oldGeographicMapCellPosition int64) int64 {
    var l_direction int64 = p_direction
    _ = l_direction
    var l_oldGeographicMapCellPosition int64 = p_oldGeographicMapCellPosition
    _ = l_oldGeographicMapCellPosition
        var l_LOCATION_CHANGE int64 = 1
        _ = l_LOCATION_CHANGE
        var jcont_N70056 bool = false
_ = jcont_N70056
        for {
            var jswitch_N70056 int64 = l_direction
_ = jswitch_N70056
            if (jswitch_N70056 == 0) {
                return ji(jm_getColumn_0(l_oldGeographicMapCellPosition) - l_LOCATION_CHANGE)
            } else if (jswitch_N70056 == 1) {
                return ji(jm_getColumn_0(l_oldGeographicMapCellPosition) + l_LOCATION_CHANGE)
            } else if (jswitch_N70056 == 2) {
                return jm_getColumn_0(l_oldGeographicMapCellPosition)
            } else if (jswitch_N70056 == 3) {
                return jm_getColumn_0(l_oldGeographicMapCellPosition)
            } else {
                jthrow(Exception__new_1(jr_literal(&jls_85dcecf8f8d1, "Only Four Directions")))
                if (jexc != 0) {
    break
    }
            }
            break
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicGeographicMapUtil__m_isSameCellPosition_2__pOO(this int64, p_fromGeographicMapCellPosition int64, p_toGeographicMapCellPosition int64) int64 {
    var l_fromGeographicMapCellPosition int64 = p_fromGeographicMapCellPosition
    _ = l_fromGeographicMapCellPosition
    var l_toGeographicMapCellPosition int64 = p_toGeographicMapCellPosition
    _ = l_toGeographicMapCellPosition
        var l_fromColumn int64 = jm_getColumn_0(l_fromGeographicMapCellPosition)
        _ = l_fromColumn
        if (jexc != 0) {
    return 0
    }
        var l_fromRow int64 = jm_getRow_0(l_fromGeographicMapCellPosition)
        _ = l_fromRow
        if (jexc != 0) {
    return 0
    }
        var l_goColumn int64 = jm_getColumn_0(l_toGeographicMapCellPosition)
        _ = l_goColumn
        if (jexc != 0) {
    return 0
    }
        var l_goRow int64 = jm_getRow_0(l_toGeographicMapCellPosition)
        _ = l_goRow
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jt(jb(l_fromColumn == l_goColumn)) && jt(jb(l_fromRow == l_goRow)))) {
            return 1
        } else {
            return 0
        }
    return 0
    return 0
}
func BasicGeographicMapUtil__m_createAllBinaryTiledLayerArray_1__pA(this int64, p_geographicMapInterfaceArray int64) int64 {
    var l_geographicMapInterfaceArray int64 = p_geographicMapInterfaceArray
    _ = l_geographicMapInterfaceArray
        var l_tiledLayerArray int64 = jr_newArray(jr_alen(l_geographicMapInterfaceArray))
        _ = l_tiledLayerArray
        if (jexc != 0) {
    return 0
    }
        return jm_getAllBinaryTiledLayerArray_3__hAAI(this, l_geographicMapInterfaceArray, l_tiledLayerArray, 0)
    return 0
    return 0
}
func BasicGeographicMapUtil__m_getAllBinaryTiledLayerArray_3__pAAI(this int64, p_geographicMapInterfaceArray int64, p_tiledLayerArray int64, p_startIndex int64) int64 {
    var l_geographicMapInterfaceArray int64 = p_geographicMapInterfaceArray
    _ = l_geographicMapInterfaceArray
    var l_tiledLayerArray int64 = p_tiledLayerArray
    _ = l_tiledLayerArray
    var l_startIndex int64 = p_startIndex
    _ = l_startIndex
        var l_geographicMapInterface int64 = 0
        _ = l_geographicMapInterface
        var l_size int64 = jr_alen(l_geographicMapInterfaceArray)
        _ = l_size
        var l_count int64 = 0
        _ = l_count
        {
            var l_index int64 = ji(l_size + l_startIndex)
        _ = l_index
            var jfirst_N70989 bool = true
_ = jfirst_N70989
            for {
                jfirst_N70989 = false
                if (!jt(jb(jr_predec(&l_index) >= l_startIndex))) {
                    break
                }
            l_geographicMapInterface = jr_aget(l_geographicMapInterfaceArray, l_index)
            if (jexc != 0) {
    break
    }
            jr_aset(l_tiledLayerArray, jr_postinc(&l_count), jm_getAllBinaryTiledLayer_0(l_geographicMapInterface))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return l_tiledLayerArray
    return 0
    return 0
}
func BasicGeographicMapUtil__m_move_3__pAII(this int64, p_geographicMapInterfaceArray int64, p_dx int64, p_dy int64) int64 {
    var l_geographicMapInterfaceArray int64 = p_geographicMapInterfaceArray
    _ = l_geographicMapInterfaceArray
    var l_dx int64 = p_dx
    _ = l_dx
    var l_dy int64 = p_dy
    _ = l_dy
        var l_geographicMapInterface int64 = 0
        _ = l_geographicMapInterface
        var l_size int64 = jr_alen(l_geographicMapInterfaceArray)
        _ = l_size
        {
            var l_index int64 = l_size
        _ = l_index
            var jfirst_N71357 bool = true
_ = jfirst_N71357
            for {
                jfirst_N71357 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            l_geographicMapInterface = jr_aget(l_geographicMapInterfaceArray, l_index)
            if (jexc != 0) {
    break
    }
            jm_moveDXY_2__hII(jm_getAllBinaryTiledLayer_0(l_geographicMapInterface), l_dx, l_dy)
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
func BasicGeographicMapUtil__m_setPosition_3__pAII(this int64, p_geographicMapInterfaceArray int64, p_x int64, p_y int64) int64 {
    var l_geographicMapInterfaceArray int64 = p_geographicMapInterfaceArray
    _ = l_geographicMapInterfaceArray
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        var l_geographicMapInterface int64 = 0
        _ = l_geographicMapInterface
        var l_size int64 = jr_alen(l_geographicMapInterfaceArray)
        _ = l_size
        {
            var l_index int64 = l_size
        _ = l_index
            var jfirst_N71678 bool = true
_ = jfirst_N71678
            for {
                jfirst_N71678 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            l_geographicMapInterface = jr_aget(l_geographicMapInterfaceArray, l_index)
            if (jexc != 0) {
    break
    }
            jm_setPosition_3__hIII(jm_getAllBinaryTiledLayer_0(l_geographicMapInterface), l_x, l_y, jm_getZP_0(jm_getAllBinaryTiledLayer_0(l_geographicMapInterface)))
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
var jls_85dcecf8f8d1 int64 = 0

