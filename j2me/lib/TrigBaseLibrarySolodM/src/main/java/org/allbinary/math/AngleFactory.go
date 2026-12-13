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

// jclass AngleFactory extends Object
// jfield AngleFactory logUtil TOTAL_ANGLE QUARTER_TOTAL_ANGLE angleArray NEGATIVE_ONE NOT_ANGLE DOWN UP LEFT RIGHT frameUtil
var AngleFactory__sinit int64 = 0
var AngleFactory__sv_instance int64 = 0
func AngleFactory__sget_instance() int64 {
    AngleFactory__clinit()
    return AngleFactory__sv_instance
    return 0
}
func AngleFactory__sset_instance(v int64) int64 {
    AngleFactory__clinit()
    AngleFactory__sv_instance = v
    return v
    return 0
}
func AngleFactory__clinit() int64 {
    if (AngleFactory__sinit != 0) {
        return 0
    }
    AngleFactory__sinit = 1
    Object__clinit()
    AngleFactory__sv_instance = AngleFactory__new_0()
    return 0
    return 0
}
func AngleFactory__initFields(this int64) int64 {
    AngleFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    AngleFactory__uset_TOTAL_ANGLE(this, 360)
    if (jexc != 0) {
        return 0
    }
    AngleFactory__uset_QUARTER_TOTAL_ANGLE(this, 90)
    if (jexc != 0) {
        return 0
    }
    AngleFactory__uset_angleArray(this, jr_newArray(AngleFactory__uget_TOTAL_ANGLE(this)))
    if (jexc != 0) {
        return 0
    }
    AngleFactory__uset_NEGATIVE_ONE(this, jr_i16((-1)))
    if (jexc != 0) {
        return 0
    }
    AngleFactory__uset_NOT_ANGLE(this, NamedAngle__new_2(AngleFactory__uget_NEGATIVE_ONE(this), jgetf_EMPTY(CommonStrings__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    AngleFactory__uset_frameUtil(this, FrameUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func AngleFactory__s_getInstance_0() int64 {
    AngleFactory__clinit()
        return AngleFactory__sget_instance()
    return 0
    return 0
}
func AngleFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    AngleFactory__initFields(this)
        var l_commonPhoneStrings int64 = CommonPhoneStrings__s_getInstance_0()
        _ = l_commonPhoneStrings
        if (jexc != 0) {
    return 0
    }
        var l_total int64 = jr_i16(jr_alen(AngleFactory__uget_angleArray(this)))
        _ = l_total
        AngleFactory__uset_UP(this, NamedAngle__new_2(jr_i16(0), jgetf_UP(l_commonPhoneStrings)))
        if (jexc != 0) {
    return 0
    }
        jr_aset(AngleFactory__uget_angleArray(this), 0, AngleFactory__uget_UP(this))
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 1
        _ = l_index
            var jfirst_N68529 bool = true
_ = jfirst_N68529
            for {
                if (!jfirst_N68529) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N68529 = false
                if (!jt(jb(l_index < 90))) {
                    break
                }
            jr_aset(AngleFactory__uget_angleArray(this), l_index, Angle__new_1(jr_i16(l_index)))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        AngleFactory__uset_RIGHT(this, NamedAngle__new_2(jr_i16(90), jgetf_RIGHT(l_commonPhoneStrings)))
        if (jexc != 0) {
    return 0
    }
        jr_aset(AngleFactory__uget_angleArray(this), 90, AngleFactory__uget_RIGHT(this))
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 91
        _ = l_index
            var jfirst_N68764 bool = true
_ = jfirst_N68764
            for {
                if (!jfirst_N68764) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N68764 = false
                if (!jt(jb(l_index < 180))) {
                    break
                }
            jr_aset(AngleFactory__uget_angleArray(this), l_index, Angle__new_1(jr_i16(l_index)))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        AngleFactory__uset_DOWN(this, NamedAngle__new_2(jr_i16(180), jgetf_DOWN(l_commonPhoneStrings)))
        if (jexc != 0) {
    return 0
    }
        jr_aset(AngleFactory__uget_angleArray(this), 180, AngleFactory__uget_DOWN(this))
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 181
        _ = l_index
            var jfirst_N68999 bool = true
_ = jfirst_N68999
            for {
                if (!jfirst_N68999) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N68999 = false
                if (!jt(jb(l_index < 270))) {
                    break
                }
            jr_aset(AngleFactory__uget_angleArray(this), l_index, Angle__new_1(jr_i16(l_index)))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        AngleFactory__uset_LEFT(this, NamedAngle__new_2(jr_i16(270), jgetf_LEFT(l_commonPhoneStrings)))
        if (jexc != 0) {
    return 0
    }
        jr_aset(AngleFactory__uget_angleArray(this), 270, AngleFactory__uget_LEFT(this))
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 271
        _ = l_index
            var jfirst_N69234 bool = true
_ = jfirst_N69234
            for {
                if (!jfirst_N69234) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N69234 = false
                if (!jt(jb(l_index < l_total))) {
                    break
                }
            jr_aset(AngleFactory__uget_angleArray(this), l_index, Angle__new_1(jr_i16(l_index)))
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
func AngleFactory__new_0() int64 {
    AngleFactory__clinit()
    var this int64 = jnew(jcid_AngleFactory, jsize_AngleFactory)
    _ = this
    AngleFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AngleFactory__m_getAt_1__pI(this int64, p_index int64) int64 {
    var l_index int64 = p_index
    _ = l_index
        var l_adjustedIndex int64 = jm_adjustAngleToFrameAngle_1__hI(AngleFactory__uget_frameUtil(this), l_index)
        _ = l_adjustedIndex
        if (jexc != 0) {
    return 0
    }
        return jr_aget(AngleFactory__uget_angleArray(this), l_adjustedIndex)
    return 0
    return 0
}
func AngleFactory__m_getClosestDirection_1__pI(this int64, p_angle int64) int64 {
    var l_angle int64 = p_angle
    _ = l_angle
        if jt(jb(jt((jb(jt(jb(l_angle >= 315)) && jt(jb(l_angle < 360))))) || jt((jb(jt(jb(l_angle >= 0)) && jt(jb(l_angle < 45))))))) {
            return AngleFactory__uget_UP(this)
        } else if jt(jb(jt(jb(l_angle >= 45)) && jt(jb(l_angle < 135)))) {
            return AngleFactory__uget_RIGHT(this)
        } else if jt(jb(jt(jb(l_angle >= 135)) && jt(jb(l_angle < 225)))) {
            return AngleFactory__uget_DOWN(this)
        } else if jt(jb(jt(jb(l_angle >= 225)) && jt(jb(l_angle < 315)))) {
            return AngleFactory__uget_LEFT(this)
        }
        jthrow(RuntimeException__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AngleFactory__m_getGeneralDirection_0(this int64) int64 {
        return AngleFactory__uget_NOT_ANGLE(this)
    return 0
    return 0
}
func AngleFactory__s_main_1__pA(p_args int64) int64 {
    AngleFactory__clinit()
    var l_args int64 = p_args
    _ = l_args
        var l_stringMaker int64 = StringMaker__new_0()
        _ = l_stringMaker
        if (jexc != 0) {
    return 0
    }
        var l_angleFactory int64 = AngleFactory__s_getInstance_0()
        _ = l_angleFactory
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N70150 bool = true
_ = jfirst_N70150
            for {
                if (!jfirst_N70150) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N70150 = false
                if (!jt(jb(l_index < 360))) {
                    break
                }
            jm_append_1__hS(jm_appendshort_1__hI(jm_append_1__hS(jm_appendint_1__hI(l_stringMaker, l_index), jgetf_FORWARD_SLASH(CommonSeps__s_getInstance_0())), jm_getValue_0(jm_getClosestDirection_1__hI(l_angleFactory, l_index))), jgetf_NEW_LINE(CommonSeps__s_getInstance_0()))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSSS(LogUtil__s_getInstance_0(), jm_toString_0(l_stringMaker), jr_literal(&jls_08e92cfc3d7e, "main"), jr_literal(&jls_08e92cfc3d7e, "main"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_08e92cfc3d7e int64 = 0

