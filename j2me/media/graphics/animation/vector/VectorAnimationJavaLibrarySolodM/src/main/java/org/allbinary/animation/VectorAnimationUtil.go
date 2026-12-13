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
// jpackage org.allbinary.animation

// jclass VectorAnimationUtil extends Object
var VectorAnimationUtil__sinit int64 = 0
var VectorAnimationUtil__sv_instance int64 = 0
func VectorAnimationUtil__sget_instance() int64 {
    VectorAnimationUtil__clinit()
    return VectorAnimationUtil__sv_instance
    return 0
}
func VectorAnimationUtil__sset_instance(v int64) int64 {
    VectorAnimationUtil__clinit()
    VectorAnimationUtil__sv_instance = v
    return v
    return 0
}
func VectorAnimationUtil__clinit() int64 {
    if (VectorAnimationUtil__sinit != 0) {
        return 0
    }
    VectorAnimationUtil__sinit = 1
    Object__clinit()
    VectorAnimationUtil__sv_instance = VectorAnimationUtil__new_0()
    return 0
    return 0
}
func VectorAnimationUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func VectorAnimationUtil__s_getInstance_0() int64 {
    VectorAnimationUtil__clinit()
        return VectorAnimationUtil__sget_instance()
    return 0
    return 0
}
func VectorAnimationUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    VectorAnimationUtil__initFields(this)
    return 0
    return 0
}
func VectorAnimationUtil__new_0() int64 {
    VectorAnimationUtil__clinit()
    var this int64 = jnew(jcid_VectorAnimationUtil, jsize_VectorAnimationUtil)
    _ = this
    VectorAnimationUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func VectorAnimationUtil__m_toAnimationArrayFromListOfPointListWithPointsPerFrame_2__pOI(this int64, p_vector int64, p_pointsPerFrame int64) int64 {
    var l_vector int64 = p_vector
    _ = l_vector
    var l_pointsPerFrame int64 = p_pointsPerFrame
    _ = l_pointsPerFrame
        var l_size int64 = jm_size_0(l_vector)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        var l_points int64 = jr_newArray3(l_size, l_pointsPerFrame, 2)
        _ = l_points
        if (jexc != 0) {
    return 0
    }
        var l_nextBasicArrayList int64 = 0
        _ = l_nextBasicArrayList
        var l_framePoints int64 = 0
        _ = l_framePoints
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N66680 bool = true
_ = jfirst_N66680
            for {
                if (!jfirst_N66680) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N66680 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_nextBasicArrayList = jr_aget(jgetf_objectArray(l_vector), l_index)
            if (jexc != 0) {
    break
    }
            l_framePoints = jm_toFrameArrayFromPointBasicArrayList_1__hO__xBasicArrayList(this, l_nextBasicArrayList)
            if (jexc != 0) {
    break
    }
            {
                var l_pointIndex int64 = 0
            _ = l_pointIndex
                var jfirst_N66784 bool = true
_ = jfirst_N66784
                for {
                    if (!jfirst_N66784) {
                        l_pointIndex = ji(l_pointIndex + 1)
                    }
                    jfirst_N66784 = false
                    if (!jt(jb(l_pointIndex < jr_alen(l_framePoints)))) {
                        break
                    }
                jr_aset(jr_aget(jr_aget(l_points, l_index), l_pointIndex), 0, jr_aget(jr_aget(l_framePoints, l_pointIndex), 0))
                if (jexc != 0) {
    break
    }
                jr_aset(jr_aget(jr_aget(l_points, l_index), l_pointIndex), 1, jr_aget(jr_aget(l_framePoints, l_pointIndex), 1))
                if (jexc != 0) {
    break
    }
                }
            }
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return l_points
    return 0
    return 0
}
func VectorAnimationUtil__m_toAnimationArrayFromListOfPointList_1__pO(this int64, p_vector int64) int64 {
    var l_vector int64 = p_vector
    _ = l_vector
        var l_size int64 = jm_size_0(l_vector)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        var l_points int64 = jr_newArray3(l_size, 0, 0)
        _ = l_points
        if (jexc != 0) {
    return 0
    }
        var l_nextBasicArrayList int64 = 0
        _ = l_nextBasicArrayList
        var l_framePoints int64 = 0
        _ = l_framePoints
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N67376 bool = true
_ = jfirst_N67376
            for {
                if (!jfirst_N67376) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N67376 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_nextBasicArrayList = jr_aget(jgetf_objectArray(l_vector), l_index)
            if (jexc != 0) {
    break
    }
            l_framePoints = jm_toFrameArrayFromPointBasicArrayList_1__hO__xBasicArrayList(this, l_nextBasicArrayList)
            if (jexc != 0) {
    break
    }
            jr_aset(l_points, l_index, jr_newArray2(jr_alen(l_framePoints), 2))
            if (jexc != 0) {
    break
    }
            {
                var l_pointIndex int64 = 0
            _ = l_pointIndex
                var jfirst_N67548 bool = true
_ = jfirst_N67548
                for {
                    if (!jfirst_N67548) {
                        l_pointIndex = ji(l_pointIndex + 1)
                    }
                    jfirst_N67548 = false
                    if (!jt(jb(l_pointIndex < jr_alen(l_framePoints)))) {
                        break
                    }
                jr_aset(jr_aget(jr_aget(l_points, l_index), l_pointIndex), 0, jr_aget(jr_aget(l_framePoints, l_pointIndex), 0))
                if (jexc != 0) {
    break
    }
                jr_aset(jr_aget(jr_aget(l_points, l_index), l_pointIndex), 1, jr_aget(jr_aget(l_framePoints, l_pointIndex), 1))
                if (jexc != 0) {
    break
    }
                }
            }
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return l_points
    return 0
    return 0
}
func VectorAnimationUtil__m_toFrameArrayFromPointBasicArrayList_1__pO(this int64, p_list int64) int64 {
    var l_list int64 = p_list
    _ = l_list
        var l_points int64 = jr_newArray2(jm_size_0(l_list), 2)
        _ = l_points
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jm_size_0(l_list)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N68045 bool = true
_ = jfirst_N68045
            for {
                if (!jfirst_N68045) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N68045 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            var l_nextPoint int64 = jr_aget(jgetf_objectArray(l_list), l_index)
            _ = l_nextPoint
            if (jexc != 0) {
    break
    }
            jr_aset(jr_aget(l_points, l_index), 0, jm_getX_0(l_nextPoint))
            if (jexc != 0) {
    break
    }
            jr_aset(jr_aget(l_points, l_index), 1, jm_getY_0(l_nextPoint))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return l_points
    return 0
    return 0
}

