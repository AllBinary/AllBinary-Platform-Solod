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
// jpackage org.allbinary.logic.math.permutations

// jclass OrderedObjectArrayPermutationUtil extends Object
// jfield OrderedObjectArrayPermutationUtil TOTAL_ITERATIONS_TABLE FINISHED
var OrderedObjectArrayPermutationUtil__sinit int64 = 0
var OrderedObjectArrayPermutationUtil__sv_instance int64 = 0
func OrderedObjectArrayPermutationUtil__sget_instance() int64 {
    OrderedObjectArrayPermutationUtil__clinit()
    return OrderedObjectArrayPermutationUtil__sv_instance
    return 0
}
func OrderedObjectArrayPermutationUtil__sset_instance(v int64) int64 {
    OrderedObjectArrayPermutationUtil__clinit()
    OrderedObjectArrayPermutationUtil__sv_instance = v
    return v
    return 0
}
func OrderedObjectArrayPermutationUtil__clinit() int64 {
    if (OrderedObjectArrayPermutationUtil__sinit != 0) {
        return 0
    }
    OrderedObjectArrayPermutationUtil__sinit = 1
    Object__clinit()
    OrderedObjectArrayPermutationUtil__sv_instance = OrderedObjectArrayPermutationUtil__new_0()
    return 0
    return 0
}
func OrderedObjectArrayPermutationUtil__initFields(this int64) int64 {
    OrderedObjectArrayPermutationUtil__uset_TOTAL_ITERATIONS_TABLE(this, jr_literal(&jls_8b9daf783a88, "Total Iterations: "))
    if (jexc != 0) {
        return 0
    }
    OrderedObjectArrayPermutationUtil__uset_FINISHED(this, jr_literal(&jls_349320056e12, "\x0aFINISHED"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func OrderedObjectArrayPermutationUtil__s_getInstance_0() int64 {
    OrderedObjectArrayPermutationUtil__clinit()
        return OrderedObjectArrayPermutationUtil__sget_instance()
    return 0
    return 0
}
func OrderedObjectArrayPermutationUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    OrderedObjectArrayPermutationUtil__initFields(this)
    return 0
    return 0
}
func OrderedObjectArrayPermutationUtil__new_0() int64 {
    OrderedObjectArrayPermutationUtil__clinit()
    var this int64 = jnew(jcid_OrderedObjectArrayPermutationUtil, jsize_OrderedObjectArrayPermutationUtil)
    _ = this
    OrderedObjectArrayPermutationUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func OrderedObjectArrayPermutationUtil__m_getNext_1__pA(this int64, p_data int64) int64 {
    var l_data int64 = p_data
    _ = l_data
        var l_length int64 = jr_alen(l_data)
        _ = l_length
        var l_i int64 = ji(l_length - 1)
        _ = l_i
        var l_tsUtil int64 = TsUtil__s_getInstance_0()
        _ = l_tsUtil
        if (jexc != 0) {
    return 0
    }
        for jt(jb(jm_hashCode_1__hO(l_tsUtil, jr_aget(l_data, ji(l_i - 1))) >= jm_hashCode_1__hO(l_tsUtil, jr_aget(l_data, l_i)))) {
            l_i = ji(l_i - 1)
        }
        if (jexc != 0) {
    return 0
    }
        var l_j int64 = l_length
        _ = l_j
        for jt(jb(jm_hashCode_1__hO(l_tsUtil, jr_aget(l_data, ji(l_j - 1))) <= jm_hashCode_1__hO(l_tsUtil, jr_aget(l_data, ji(l_i - 1))))) {
            l_j = ji(l_j - 1)
        }
        if (jexc != 0) {
    return 0
    }
        jm_swap_3__hAII(this, l_data, ji(l_i - 1), ji(l_j - 1))
        if (jexc != 0) {
    return 0
    }
        l_i = ji(l_i + 1)
        l_j = l_length
        for jt(jb(l_i < l_j)) {
            jm_swap_3__hAII(this, l_data, ji(l_i - 1), ji(l_j - 1))
            if (jexc != 0) {
    break
    }
            l_i = ji(l_i + 1)
            l_j = ji(l_j - 1)
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func OrderedObjectArrayPermutationUtil__m_swap_3__pAII(this int64, p_data int64, p_a int64, p_b int64) int64 {
    var l_data int64 = p_data
    _ = l_data
    var l_a int64 = p_a
    _ = l_a
    var l_b int64 = p_b
    _ = l_b
        var l_temp int64 = jr_aget(l_data, l_a)
        _ = l_temp
        if (jexc != 0) {
    return 0
    }
        jr_aset(l_data, l_a, jr_aget(l_data, l_b))
        if (jexc != 0) {
    return 0
    }
        jr_aset(l_data, l_b, l_temp)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func OrderedObjectArrayPermutationUtil__m_factorial_1__pI(this int64, p_dataLength int64) int64 {
    var l_dataLength int64 = p_dataLength
    _ = l_dataLength
        var l_temp int64 = 1
        _ = l_temp
        if jt(jb(l_dataLength > 1)) {
            {
                var l_i int64 = 1
            _ = l_i
                var jfirst_N68028 bool = true
_ = jfirst_N68028
                for {
                    if (!jfirst_N68028) {
                        l_i = ji(l_i + 1)
                    }
                    jfirst_N68028 = false
                    if (!jt(jb(l_i <= l_dataLength))) {
                        break
                    }
                l_temp = jlmul(l_temp, l_i)
                }
            }
        }
        return l_temp
    return 0
    return 0
}
func OrderedObjectArrayPermutationUtil__m_generate_2__pAO(this int64, p_data int64, p_visitor int64) int64 {
    var l_data int64 = p_data
    _ = l_data
    var l_visitor int64 = p_visitor
    _ = l_visitor
        var l_iterations int64 = jm_factorial_1__hI(this, jr_alen(l_data))
        _ = l_iterations
        if (jexc != 0) {
    return 0
    }
        jr_print(OrderedObjectArrayPermutationUtil__uget_TOTAL_ITERATIONS_TABLE(this))
        if (jexc != 0) {
    return 0
    }
        jr_println(jr_strOfLong(l_iterations))
        if (jexc != 0) {
    return 0
    }
        {
            var l_count int64 = 0
        _ = l_count
            var jfirst_N68318 bool = true
_ = jfirst_N68318
            for {
                if (!jfirst_N68318) {
                    l_count = jladd(l_count, 1)
                }
                jfirst_N68318 = false
                if (!jt(jb(l_count < jlsub(l_iterations, 1)))) {
                    break
                }
            jm_getNext_1__hA(this, l_data)
            if (jexc != 0) {
    break
    }
            jm_visit_1__hO(l_visitor, this)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        jr_println(OrderedObjectArrayPermutationUtil__uget_FINISHED(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func OrderedObjectArrayPermutationUtil__s_main_1__pA(p_args int64) int64 {
    OrderedObjectArrayPermutationUtil__clinit()
    var l_args int64 = p_args
    _ = l_args
        var l_TOTAL int64 = 7
        _ = l_TOTAL
        var l_data int64 = jr_newArray(l_TOTAL)
        _ = l_data
        if (jexc != 0) {
    return 0
    }
        {
            var l_i int64 = 0
        _ = l_i
            var jfirst_N68670 bool = true
_ = jfirst_N68670
            for {
                if (!jfirst_N68670) {
                    l_i = ji(l_i + 1)
                }
                jfirst_N68670 = false
                if (!jt(jb(l_i < l_TOTAL))) {
                    break
                }
            jr_aset(l_data, l_i, ComparableObject__new_0())
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        Arrays__s_sortObjects_1(l_data)
        if (jexc != 0) {
    return 0
    }
        var l_permutationVisitor int64 = ObjectPermutationVisitor__new_1(l_data)
        _ = l_permutationVisitor
        if (jexc != 0) {
    return 0
    }
        var l_ORIGINAL_DATA_LABEL int64 = jr_literal(&jls_11314278cb9f, "Original Data: ")
        _ = l_ORIGINAL_DATA_LABEL
        jr_print(l_ORIGINAL_DATA_LABEL)
        if (jexc != 0) {
    return 0
    }
        jm_visit_1__hA(l_permutationVisitor, l_data)
        if (jexc != 0) {
    return 0
    }
        jm_generate_2__hAO(OrderedObjectArrayPermutationUtil__s_getInstance_0(), l_data, l_permutationVisitor)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_8b9daf783a88 int64 = 0
var jls_349320056e12 int64 = 0
var jls_11314278cb9f int64 = 0

