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
// jpackage org.allbinary.logic.math

// jclass SmallLongFactory extends Object
// jfield SmallLongFactory NEGATIVE_MAX POSITIVE_MAX INTEGER_ARRAY STRING_ARRAY MIN lastMin lastNegativeMin
var SmallLongFactory__sinit int64 = 0
var SmallLongFactory__sv_instance int64 = 0
func SmallLongFactory__sget_instance() int64 {
    SmallLongFactory__clinit()
    return SmallLongFactory__sv_instance
    return 0
}
func SmallLongFactory__sset_instance(v int64) int64 {
    SmallLongFactory__clinit()
    SmallLongFactory__sv_instance = v
    return v
    return 0
}
func SmallLongFactory__clinit() int64 {
    if (SmallLongFactory__sinit != 0) {
        return 0
    }
    SmallLongFactory__sinit = 1
    Object__clinit()
    SmallLongFactory__sv_instance = SmallLongFactory__new_0()
    return 0
    return 0
}
func SmallLongFactory__initFields(this int64) int64 {
    SmallLongFactory__uset_NEGATIVE_MAX(this, 500)
    if (jexc != 0) {
        return 0
    }
    SmallLongFactory__uset_POSITIVE_MAX(this, 721)
    if (jexc != 0) {
        return 0
    }
    SmallLongFactory__uset_INTEGER_ARRAY(this, jr_newArray(ji(SmallLongFactory__uget_NEGATIVE_MAX(this) + SmallLongFactory__uget_POSITIVE_MAX(this))))
    if (jexc != 0) {
        return 0
    }
    SmallLongFactory__uset_STRING_ARRAY(this, jr_newArray(ji(SmallLongFactory__uget_NEGATIVE_MAX(this) + SmallLongFactory__uget_POSITIVE_MAX(this))))
    if (jexc != 0) {
        return 0
    }
    SmallLongFactory__uset_MIN(this, 0)
    if (jexc != 0) {
        return 0
    }
    SmallLongFactory__uset_lastMin(this, 0)
    if (jexc != 0) {
        return 0
    }
    SmallLongFactory__uset_lastNegativeMin(this, 0)
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func SmallLongFactory__s_getInstance_0() int64 {
    SmallLongFactory__clinit()
        return SmallLongFactory__sget_instance()
    return 0
    return 0
}
func SmallLongFactory__m_initWithRange_2__pII(this int64, p_value int64, p_negativeValue int64) int64 {
    var l_value int64 = p_value
    _ = l_value
    var l_negativeValue int64 = p_negativeValue
    _ = l_negativeValue
        {
            var l_index int64 = ji(l_value - 1)
        _ = l_index
            var jfirst_N66454 bool = true
_ = jfirst_N66454
            for {
                if (!jfirst_N66454) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N66454 = false
                if (!jt(jb(l_index >= SmallLongFactory__uget_lastMin(this)))) {
                    break
                }
            jr_aset(SmallLongFactory__uget_INTEGER_ARRAY(this), ji(l_index + SmallLongFactory__uget_NEGATIVE_MAX(this)), Long__new_1(l_index))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = ji(l_negativeValue - 1)
        _ = l_index
            var jfirst_N66615 bool = true
_ = jfirst_N66615
            for {
                if (!jfirst_N66615) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N66615 = false
                if (!jt(jb(l_index >= SmallLongFactory__uget_lastNegativeMin(this)))) {
                    break
                }
            jr_aset(SmallLongFactory__uget_INTEGER_ARRAY(this), l_index, Long__new_1(ji(0 - l_index)))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        if jt(jb(SmallLongFactory__uget_lastMin(this) < l_value)) {
            SmallLongFactory__uset_lastMin(this, l_value)
            SmallLongFactory__uset_MIN(this, l_value)
        }
        if jt(jb(SmallLongFactory__uget_lastNegativeMin(this) < l_negativeValue)) {
            SmallLongFactory__uset_lastNegativeMin(this, l_negativeValue)
        }
    return 0
    return 0
}
func SmallLongFactory__m_init_0(this int64) int64 {
        if jt(jb(jr_aget(SmallLongFactory__uget_INTEGER_ARRAY(this), 0) == 0)) {
            if jt(jb(jt(jb(SmallLongFactory__uget_lastMin(this) < SmallLongFactory__uget_POSITIVE_MAX(this))) || jt(jb(SmallLongFactory__uget_lastNegativeMin(this) < SmallLongFactory__uget_NEGATIVE_MAX(this))))) {
                {
                    var l_index int64 = ji(SmallLongFactory__uget_POSITIVE_MAX(this) - 1)
                _ = l_index
                    var jfirst_N67075 bool = true
_ = jfirst_N67075
                    for {
                        if (!jfirst_N67075) {
                            l_index = ji(l_index - 1)
                        }
                        jfirst_N67075 = false
                        if (!jt(jb(l_index >= SmallLongFactory__uget_lastMin(this)))) {
                            break
                        }
                    jr_aset(SmallLongFactory__uget_INTEGER_ARRAY(this), ji(l_index + SmallLongFactory__uget_NEGATIVE_MAX(this)), Long__new_1(l_index))
                    if (jexc != 0) {
    break
    }
                    }
                }
                if (jexc != 0) {
    return 0
    }
                {
                    var l_index int64 = ji(SmallLongFactory__uget_NEGATIVE_MAX(this) - 1)
                _ = l_index
                    var jfirst_N67239 bool = true
_ = jfirst_N67239
                    for {
                        if (!jfirst_N67239) {
                            l_index = ji(l_index - 1)
                        }
                        jfirst_N67239 = false
                        if (!jt(jb(l_index >= SmallLongFactory__uget_lastNegativeMin(this)))) {
                            break
                        }
                    jr_aset(SmallLongFactory__uget_INTEGER_ARRAY(this), l_index, Long__new_1(ji(0 - l_index)))
                    if (jexc != 0) {
    break
    }
                    }
                }
                if (jexc != 0) {
    return 0
    }
                SmallLongFactory__uset_lastMin(this, SmallLongFactory__uget_POSITIVE_MAX(this))
                SmallLongFactory__uset_lastNegativeMin(this, SmallLongFactory__uget_NEGATIVE_MAX(this))
            }
        }
    return 0
    return 0
}
func SmallLongFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    SmallLongFactory__initFields(this)
    return 0
    return 0
}
func SmallLongFactory__new_0() int64 {
    SmallLongFactory__clinit()
    var this int64 = jnew(jcid_SmallLongFactory, jsize_SmallLongFactory)
    _ = this
    SmallLongFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func SmallLongFactory__m_getInstanceNoThrow_1__pL(this int64, p_index int64) int64 {
    var l_index int64 = p_index
    _ = l_index
        if jt(jb(jladd(l_index, SmallLongFactory__uget_NEGATIVE_MAX(this)) > ji(jr_alen(SmallLongFactory__uget_INTEGER_ARRAY(this)) - 1))) {
            return jr_aget(SmallLongFactory__uget_INTEGER_ARRAY(this), ji((-1) + SmallLongFactory__uget_NEGATIVE_MAX(this)))
        }
        return jr_aget(SmallLongFactory__uget_INTEGER_ARRAY(this), ji((ji(l_index)) + SmallLongFactory__uget_NEGATIVE_MAX(this)))
    return 0
    return 0
}
func SmallLongFactory__m_getString_1__pI(this int64, p_index int64) int64 {
    var l_index int64 = p_index
    _ = l_index
        var l_i int64 = ji(l_index + SmallLongFactory__uget_NEGATIVE_MAX(this))
        _ = l_i
        if jt(jb(jr_aget(SmallLongFactory__uget_STRING_ARRAY(this), l_i) == 0)) {
            jr_aset(SmallLongFactory__uget_STRING_ARRAY(this), l_i, jm_toString_0(jr_aget(SmallLongFactory__uget_INTEGER_ARRAY(this), l_i)))
            if (jexc != 0) {
    return 0
    }
        }
        return jr_aget(SmallLongFactory__uget_STRING_ARRAY(this), l_i)
    return 0
    return 0
}

