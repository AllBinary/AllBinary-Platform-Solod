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

// jclass GeographicMapCellHistoryProgress extends GeographicMapCellHistoryProgressBase
// jfield GeographicMapCellHistoryProgress totalVisitedArray geographicMapCellHistoryArray
var GeographicMapCellHistoryProgress__sinit int64 = 0
func GeographicMapCellHistoryProgress__clinit() int64 {
    if (GeographicMapCellHistoryProgress__sinit != 0) {
        return 0
    }
    GeographicMapCellHistoryProgress__sinit = 1
    GeographicMapCellHistoryProgressBase__clinit()
    return 0
    return 0
}
func GeographicMapCellHistoryProgress__initFields(this int64) int64 {
    GeographicMapCellHistoryProgress__uset_totalVisitedArray(this, jgetf_NULL_INT_ARRAY(NullUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    GeographicMapCellHistoryProgress__uset_geographicMapCellHistoryArray(this, GeographicMapCellHistory__sget_NULL_GEOGRPAHIC_MAP_HISTORY_ARRAY())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GeographicMapCellHistoryProgress__init_1(this int64, p_geographicMapCellHistoryArray int64) int64 {
    var l_geographicMapCellHistoryArray int64 = p_geographicMapCellHistoryArray
    _ = l_geographicMapCellHistoryArray
    GeographicMapCellHistoryProgressBase__init_0(this)
    if (jexc != 0) {
        return 0
    }
    GeographicMapCellHistoryProgress__initFields(this)
        GeographicMapCellHistoryProgress__uset_geographicMapCellHistoryArray(this, l_geographicMapCellHistoryArray)
        jm_init_0(this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GeographicMapCellHistoryProgress__new_1(p_geographicMapCellHistoryArray int64) int64 {
    GeographicMapCellHistoryProgress__clinit()
    var this int64 = jnew(jcid_GeographicMapCellHistoryProgress, jsize_GeographicMapCellHistoryProgress)
    _ = this
    GeographicMapCellHistoryProgress__init_1(this, p_geographicMapCellHistoryArray)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GeographicMapCellHistoryProgress__m_init_0(this int64) int64 {
        GeographicMapCellHistoryProgress__uset_totalVisitedArray(this, jr_newArray(jr_alen(GeographicMapCellHistoryProgress__uget_geographicMapCellHistoryArray(this))))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GeographicMapCellHistoryProgress__m_isAnyProgress_0(this int64) int64 {
        var l_isProgressing int64 = 0
        _ = l_isProgressing
        var l_size int64 = jr_alen(GeographicMapCellHistoryProgress__uget_geographicMapCellHistoryArray(this))
        _ = l_size
        var l_currentTotalVisited int64 = 0
        _ = l_currentTotalVisited
        var l_totalVisited int64 = 0
        _ = l_totalVisited
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N67496 bool = true
_ = jfirst_N67496
            for {
                if (!jfirst_N67496) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N67496 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_totalVisited = jm_getTotalVisited_0(jr_aget(GeographicMapCellHistoryProgress__uget_geographicMapCellHistoryArray(this), l_index))
            if (jexc != 0) {
    break
    }
            l_currentTotalVisited = jr_aget(GeographicMapCellHistoryProgress__uget_totalVisitedArray(this), l_index)
            if (jexc != 0) {
    break
    }
            if jt(jb(l_currentTotalVisited < l_totalVisited)) {
                l_isProgressing = 1
                jr_aset(GeographicMapCellHistoryProgress__uget_totalVisitedArray(this), l_index, l_totalVisited)
                if (jexc != 0) {
    break
    }
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return l_isProgressing
    return 0
    return 0
}

