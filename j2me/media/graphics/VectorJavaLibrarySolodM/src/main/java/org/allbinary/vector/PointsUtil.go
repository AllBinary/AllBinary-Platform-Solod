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
// jpackage org.allbinary.vector

// jclass PointsUtil extends Object
var PointsUtil__sinit int64 = 0
var PointsUtil__sv_instance int64 = 0
func PointsUtil__sget_instance() int64 {
    PointsUtil__clinit()
    return PointsUtil__sv_instance
    return 0
}
func PointsUtil__sset_instance(v int64) int64 {
    PointsUtil__clinit()
    PointsUtil__sv_instance = v
    return v
    return 0
}
func PointsUtil__clinit() int64 {
    if (PointsUtil__sinit != 0) {
        return 0
    }
    PointsUtil__sinit = 1
    Object__clinit()
    PointsUtil__sv_instance = PointsUtil__new_0()
    return 0
    return 0
}
func PointsUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func PointsUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return PointsUtil__initFields(this)
    return 0
}
func PointsUtil__new_0() int64 {
    PointsUtil__clinit()
    var this int64 = jnew(jcid_PointsUtil, jsize_PointsUtil)
    _ = this
    PointsUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PointsUtil__s_getInstance_0() int64 {
    PointsUtil__clinit()
        return PointsUtil__sget_instance()
    return 0
    return 0
}
func PointsUtil__m_adjustXY_3__pAII(this int64, p_points int64, p_x int64, p_y int64) int64 {
    var l_points int64 = p_points
    _ = l_points
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        var l_size int64 = jr_alen(l_points)
        _ = l_size
        var l_newPoints int64 = jr_newArray3(l_size, 0, 0)
        _ = l_newPoints
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N66026 bool = true
_ = jfirst_N66026
            for {
                if (!jfirst_N66026) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N66026 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            var l_size2 int64 = jr_alen(jr_aget(l_points, l_index))
            _ = l_size2
            if (jexc != 0) {
    break
    }
            jr_aset(l_newPoints, l_index, jr_newArray2(l_size2, 2))
            if (jexc != 0) {
    break
    }
            {
                var l_index2 int64 = 0
            _ = l_index2
                var jfirst_N66152 bool = true
_ = jfirst_N66152
                for {
                    if (!jfirst_N66152) {
                        l_index2 = ji(l_index2 + 1)
                    }
                    jfirst_N66152 = false
                    if (!jt(jb(l_index2 < l_size2))) {
                        break
                    }
                if jt(jb(jr_aget(jr_aget(jr_aget(l_points, l_index), l_index2), 0) != 1000)) {
                    jr_aset(jr_aget(jr_aget(l_newPoints, l_index), l_index2), 0, ji(jr_aget(jr_aget(jr_aget(l_points, l_index), l_index2), 0) + l_x))
                    if (jexc != 0) {
    break
    }
                    jr_aset(jr_aget(jr_aget(l_newPoints, l_index), l_index2), 1, ji(jr_aget(jr_aget(jr_aget(l_points, l_index), l_index2), 1) + l_y))
                    if (jexc != 0) {
    break
    }
                } else {
                    jr_aset(jr_aget(jr_aget(l_newPoints, l_index), l_index2), 0, 1000)
                    if (jexc != 0) {
    break
    }
                    jr_aset(jr_aget(jr_aget(l_newPoints, l_index), l_index2), 1, 1000)
                    if (jexc != 0) {
    break
    }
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
        return l_newPoints
    return 0
    return 0
}
func PointsUtil__m_adjust_2__pAI(this int64, p_points int64, p_both int64) int64 {
    var l_points int64 = p_points
    _ = l_points
    var l_both int64 = p_both
    _ = l_both
        return jm_adjust_3__hAII(this, l_points, l_both, l_both)
    return 0
    return 0
}
func PointsUtil__m_adjust_3__pAII(this int64, p_points int64, p_x int64, p_y int64) int64 {
    var l_points int64 = p_points
    _ = l_points
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        var l_newPoints int64 = jr_newArray2(jr_alen(l_points), 2)
        _ = l_newPoints
        if (jexc != 0) {
    return 0
    }
        {
            var l_index2 int64 = 0
        _ = l_index2
            var jfirst_N67001 bool = true
_ = jfirst_N67001
            for {
                if (!jfirst_N67001) {
                    l_index2 = ji(l_index2 + 1)
                }
                jfirst_N67001 = false
                if (!jt(jb(l_index2 < jr_alen(l_points)))) {
                    break
                }
            if jt(jb(jr_aget(jr_aget(l_points, l_index2), 0) != 1000)) {
                jr_aset(jr_aget(l_newPoints, l_index2), 0, ji(jr_aget(jr_aget(l_points, l_index2), 0) + l_x))
                if (jexc != 0) {
    break
    }
                jr_aset(jr_aget(l_newPoints, l_index2), 1, ji(jr_aget(jr_aget(l_points, l_index2), 1) + l_y))
                if (jexc != 0) {
    break
    }
            } else {
                jr_aset(jr_aget(l_newPoints, l_index2), 0, 1000)
                if (jexc != 0) {
    break
    }
                jr_aset(jr_aget(l_newPoints, l_index2), 1, 1000)
                if (jexc != 0) {
    break
    }
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return l_newPoints
    return 0
    return 0
}

