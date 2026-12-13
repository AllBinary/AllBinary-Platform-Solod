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
// jpackage org.allbinary.game.rand

// jclass MyRandomFactory extends Object
// jfield MyRandomFactory mathUtil rand
var MyRandomFactory__sinit int64 = 0
var MyRandomFactory__sv_instance int64 = 0
func MyRandomFactory__sget_instance() int64 {
    MyRandomFactory__clinit()
    return MyRandomFactory__sv_instance
    return 0
}
func MyRandomFactory__sset_instance(v int64) int64 {
    MyRandomFactory__clinit()
    MyRandomFactory__sv_instance = v
    return v
    return 0
}
func MyRandomFactory__clinit() int64 {
    if (MyRandomFactory__sinit != 0) {
        return 0
    }
    MyRandomFactory__sinit = 1
    Object__clinit()
    MyRandomFactory__sv_instance = MyRandomFactory__new_0()
    return 0
    return 0
}
func MyRandomFactory__initFields(this int64) int64 {
    MyRandomFactory__uset_mathUtil(this, MathUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func MyRandomFactory__s_getInstance_0() int64 {
    MyRandomFactory__clinit()
        return MyRandomFactory__sget_instance()
    return 0
    return 0
}
func MyRandomFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    MyRandomFactory__initFields(this)
        MyRandomFactory__uset_rand(this, Random__new_1(System__s_currentTimeMillis_0()))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func MyRandomFactory__new_0() int64 {
    MyRandomFactory__clinit()
    var this int64 = jnew(jcid_MyRandomFactory, jsize_MyRandomFactory)
    _ = this
    MyRandomFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func MyRandomFactory__m_setSeed_1__pL(this int64, p_seed int64) int64 {
    var l_seed int64 = p_seed
    _ = l_seed
        MyRandomFactory__uset_rand(this, Random__new_1(l_seed))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func MyRandomFactory__m_getNextInt_1__pI(this int64, p_range int64) int64 {
    var l_range int64 = p_range
    _ = l_range
        var l_div int64 = ji((jidiv(Integer__sget_MAX_VALUE(), l_range)) + 1)
        _ = l_div
        return (jidiv(jm_nextInt_0(MyRandomFactory__uget_rand(this)), l_div))
    return 0
    return 0
}
func MyRandomFactory__m_getAbsoluteNextInt_1__pI(this int64, p_range int64) int64 {
    var l_range int64 = p_range
    _ = l_range
        return jm_abs_1__hI(MyRandomFactory__uget_mathUtil(this), jm_getNextInt_1__hI(this, l_range))
    return 0
    return 0
}
func MyRandomFactory__m_getAbsoluteNextIntAllowZero_1__pI(this int64, p_range int64) int64 {
    var l_range int64 = p_range
    _ = l_range
        if jt(jb(l_range == 0)) {
            return 0
        } else {
            return jm_abs_1__hI(MyRandomFactory__uget_mathUtil(this), jm_getNextInt_1__hI(this, l_range))
        }
    return 0
    return 0
}
func MyRandomFactory__m_shuffle_1__pA(this int64, p_intArray int64) int64 {
    var l_intArray int64 = p_intArray
    _ = l_intArray
        jm_shuffleTotal_2__hAI(this, l_intArray, ji(jr_alen(l_intArray) * 7))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func MyRandomFactory__m_shuffleTotal_2__pAI(this int64, p_intArray int64, p_shuffleTotal int64) int64 {
    var l_intArray int64 = p_intArray
    _ = l_intArray
    var l_shuffleTotal int64 = p_shuffleTotal
    _ = l_shuffleTotal
        var l_size int64 = jr_alen(l_intArray)
        _ = l_size
        var l_randomIndex int64 = 0
        _ = l_randomIndex
        var l_randomIndex2 int64 = 0
        _ = l_randomIndex2
        var l_value int64 = 0
        _ = l_value
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N68038 bool = true
_ = jfirst_N68038
            for {
                if (!jfirst_N68038) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N68038 = false
                if (!jt(jb(l_index < l_shuffleTotal))) {
                    break
                }
            l_randomIndex = jm_getAbsoluteNextIntAllowZero_1__hI(this, l_size)
            if (jexc != 0) {
    break
    }
            l_randomIndex2 = jm_getAbsoluteNextIntAllowZero_1__hI(this, l_size)
            if (jexc != 0) {
    break
    }
            l_value = jr_aget(l_intArray, l_randomIndex)
            if (jexc != 0) {
    break
    }
            jr_aset(l_intArray, l_randomIndex, jr_aget(l_intArray, l_randomIndex2))
            if (jexc != 0) {
    break
    }
            jr_aset(l_intArray, l_randomIndex2, l_value)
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
func MyRandomFactory__m_shuffle2_2__pAA(this int64, p_intArray int64, p_intArray2 int64) int64 {
    var l_intArray int64 = p_intArray
    _ = l_intArray
    var l_intArray2 int64 = p_intArray2
    _ = l_intArray2
        jm_shuffle2Total_3__hAAI(this, l_intArray, l_intArray2, ji(jr_alen(l_intArray) * 7))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func MyRandomFactory__m_shuffle2Total_3__pAAI(this int64, p_intArray int64, p_intArray2 int64, p_shuffleTotal int64) int64 {
    var l_intArray int64 = p_intArray
    _ = l_intArray
    var l_intArray2 int64 = p_intArray2
    _ = l_intArray2
    var l_shuffleTotal int64 = p_shuffleTotal
    _ = l_shuffleTotal
        var l_size int64 = jr_alen(l_intArray)
        _ = l_size
        var l_randomIndex int64 = 0
        _ = l_randomIndex
        var l_randomIndex2 int64 = 0
        _ = l_randomIndex2
        var l_value int64 = 0
        _ = l_value
        var l_value2 int64 = 0
        _ = l_value2
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N68683 bool = true
_ = jfirst_N68683
            for {
                if (!jfirst_N68683) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N68683 = false
                if (!jt(jb(l_index < l_shuffleTotal))) {
                    break
                }
            l_randomIndex = jm_getAbsoluteNextIntAllowZero_1__hI(this, l_size)
            if (jexc != 0) {
    break
    }
            l_randomIndex2 = jm_getAbsoluteNextIntAllowZero_1__hI(this, l_size)
            if (jexc != 0) {
    break
    }
            l_value = jr_aget(l_intArray, l_randomIndex)
            if (jexc != 0) {
    break
    }
            l_value2 = jr_aget(l_intArray2, l_randomIndex)
            if (jexc != 0) {
    break
    }
            jr_aset(l_intArray, l_randomIndex, jr_aget(l_intArray, l_randomIndex2))
            if (jexc != 0) {
    break
    }
            jr_aset(l_intArray, l_randomIndex2, l_value)
            if (jexc != 0) {
    break
    }
            jr_aset(l_intArray2, l_randomIndex, jr_aget(l_intArray2, l_randomIndex2))
            if (jexc != 0) {
    break
    }
            jr_aset(l_intArray2, l_randomIndex2, l_value2)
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
func MyRandomFactory__s_main_1__pA(p_args int64) int64 {
    MyRandomFactory__clinit()
    var l_args int64 = p_args
    _ = l_args
        var l_randomFactory int64 = MyRandomFactory__s_getInstance_0()
        _ = l_randomFactory
        if (jexc != 0) {
    return 0
    }
        var l_stringBuilder int64 = StringMaker__new_0()
        _ = l_stringBuilder
        if (jexc != 0) {
    return 0
    }
        var l_commonSeps int64 = CommonSeps__s_getInstance_0()
        _ = l_commonSeps
        if (jexc != 0) {
    return 0
    }
        var l_size2 int64 = 100
        _ = l_size2
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N69370 bool = true
_ = jfirst_N69370
            for {
                if (!jfirst_N69370) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N69370 = false
                if (!jt(jb(l_index < l_size2))) {
                    break
                }
            jm_append_1__hS(jm_appendint_1__hI(l_stringBuilder, jm_getAbsoluteNextInt_1__hI(l_randomFactory, 3)), jgetf_COMMA(l_commonSeps))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        jr_println(jm_toString_0(l_stringBuilder))
        if (jexc != 0) {
    return 0
    }
        jm_delete_2__hII(l_stringBuilder, 0, jm_length_0(l_stringBuilder))
        if (jexc != 0) {
    return 0
    }
        var l_intArray int64 = jr_newArray(52)
        _ = l_intArray
        if (jexc != 0) {
    return 0
    }
        var l_intArray2 int64 = jr_newArray(52)
        _ = l_intArray2
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jr_alen(l_intArray)
        _ = l_size
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N69761 bool = true
_ = jfirst_N69761
            for {
                if (!jfirst_N69761) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N69761 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            jr_aset(l_intArray, l_index, l_index)
            if (jexc != 0) {
    break
    }
            jr_aset(l_intArray2, l_index, l_index)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        jm_shuffle2_2__hAA(l_randomFactory, l_intArray, l_intArray2)
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N69948 bool = true
_ = jfirst_N69948
            for {
                if (!jfirst_N69948) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N69948 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            jm_append_1__hS(jm_appendint_1__hI(l_stringBuilder, jr_aget(l_intArray, l_index)), jgetf_COMMA(l_commonSeps))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        jr_println(jm_toString_0(l_stringBuilder))
        if (jexc != 0) {
    return 0
    }
        jm_delete_2__hII(l_stringBuilder, 0, jm_length_0(l_stringBuilder))
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N70182 bool = true
_ = jfirst_N70182
            for {
                if (!jfirst_N70182) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N70182 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            jm_append_1__hS(jm_appendint_1__hI(l_stringBuilder, jr_aget(l_intArray2, l_index)), jgetf_COMMA(l_commonSeps))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        jr_println(jm_toString_0(l_stringBuilder))
        if (jexc != 0) {
    return 0
    }
        var l_found int64 = 0
        _ = l_found
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N70400 bool = true
_ = jfirst_N70400
            for {
                if (!jfirst_N70400) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N70400 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_found = 0
            {
                var l_index2 int64 = 0
            _ = l_index2
                var jfirst_N70429 bool = true
_ = jfirst_N70429
                for {
                    if (!jfirst_N70429) {
                        l_index2 = ji(l_index2 + 1)
                    }
                    jfirst_N70429 = false
                    if (!jt(jb(l_index2 < l_size))) {
                        break
                    }
                if jt(jb(jr_aget(l_intArray, l_index2) == l_index)) {
                    l_found = 1
                }
                }
            }
            if (jexc != 0) {
    break
    }
            if jt(jnot(l_found)) {
                jthrow(RuntimeException__new_0())
            if (jexc != 0) {
    break
    }
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

