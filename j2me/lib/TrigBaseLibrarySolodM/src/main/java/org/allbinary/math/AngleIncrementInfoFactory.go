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
// jpackage org.allbinary.math

// jclass AngleIncrementInfoFactory extends Object
// jfield AngleIncrementInfoFactory angleIncrementInfo
var AngleIncrementInfoFactory__sinit int64 = 0
var AngleIncrementInfoFactory__sv_instance int64 = 0
func AngleIncrementInfoFactory__sget_instance() int64 {
    AngleIncrementInfoFactory__clinit()
    return AngleIncrementInfoFactory__sv_instance
    return 0
}
func AngleIncrementInfoFactory__sset_instance(v int64) int64 {
    AngleIncrementInfoFactory__clinit()
    AngleIncrementInfoFactory__sv_instance = v
    return v
    return 0
}
func AngleIncrementInfoFactory__clinit() int64 {
    if (AngleIncrementInfoFactory__sinit != 0) {
        return 0
    }
    AngleIncrementInfoFactory__sinit = 1
    Object__clinit()
    AngleIncrementInfoFactory__sv_instance = AngleIncrementInfoFactory__new_0()
    return 0
    return 0
}
func AngleIncrementInfoFactory__initFields(this int64) int64 {
    AngleIncrementInfoFactory__uset_angleIncrementInfo(this, jr_newArray(jgetf_TOTAL_ANGLE(AngleFactory__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func AngleIncrementInfoFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return AngleIncrementInfoFactory__initFields(this)
    return 0
}
func AngleIncrementInfoFactory__new_0() int64 {
    AngleIncrementInfoFactory__clinit()
    var this int64 = jnew(jcid_AngleIncrementInfoFactory, jsize_AngleIncrementInfoFactory)
    _ = this
    AngleIncrementInfoFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AngleIncrementInfoFactory__s_getInstance_0() int64 {
    AngleIncrementInfoFactory__clinit()
        return AngleIncrementInfoFactory__sget_instance()
    return 0
    return 0
}
func AngleIncrementInfoFactory__m_getAt_1__pI(this int64, p_angleIncrement int64) int64 {
    var l_angleIncrement int64 = p_angleIncrement
    _ = l_angleIncrement
        var l_halfAngleIncrement int64 = (jishr(l_angleIncrement, 1))
        _ = l_halfAngleIncrement
        var l_angleIncrementInfo int64 = 0
        _ = l_angleIncrementInfo
        var l_angleIncrementInfoCanBeNull int64 = jr_aget(AngleIncrementInfoFactory__uget_angleIncrementInfo(this), l_halfAngleIncrement)
        _ = l_angleIncrementInfoCanBeNull
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_angleIncrementInfoCanBeNull == 0)) {
            l_angleIncrementInfo = AngleIncrementInfo__new_1(l_angleIncrement)
            if (jexc != 0) {
    return 0
    }
            jr_aset(AngleIncrementInfoFactory__uget_angleIncrementInfo(this), l_halfAngleIncrement, l_angleIncrementInfo)
            if (jexc != 0) {
    return 0
    }
            return l_angleIncrementInfo
        } else {
            l_angleIncrementInfo = l_angleIncrementInfoCanBeNull
        }
        return l_angleIncrementInfo
    return 0
    return 0
}

