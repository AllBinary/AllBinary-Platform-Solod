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

// jclass OrderedIntArrayPermutationUtil extends Object
// jfield OrderedIntArrayPermutationUtil TOTAL_ITERATIONS_TABLE FINISHED
var OrderedIntArrayPermutationUtil__sinit int64 = 0
var OrderedIntArrayPermutationUtil__sv_instance int64 = 0
func OrderedIntArrayPermutationUtil__sget_instance() int64 {
    OrderedIntArrayPermutationUtil__clinit()
    return OrderedIntArrayPermutationUtil__sv_instance
    return 0
}
func OrderedIntArrayPermutationUtil__sset_instance(v int64) int64 {
    OrderedIntArrayPermutationUtil__clinit()
    OrderedIntArrayPermutationUtil__sv_instance = v
    return v
    return 0
}
func OrderedIntArrayPermutationUtil__clinit() int64 {
    if (OrderedIntArrayPermutationUtil__sinit != 0) {
        return 0
    }
    OrderedIntArrayPermutationUtil__sinit = 1
    Object__clinit()
    OrderedIntArrayPermutationUtil__sv_instance = OrderedIntArrayPermutationUtil__new_0()
    return 0
    return 0
}
func OrderedIntArrayPermutationUtil__initFields(this int64) int64 {
    OrderedIntArrayPermutationUtil__uset_TOTAL_ITERATIONS_TABLE(this, jr_literal(&jls_8b9daf783a88, "Total Iterations: "))
    if (jexc != 0) {
        return 0
    }
    OrderedIntArrayPermutationUtil__uset_FINISHED(this, jr_literal(&jls_349320056e12, "\x0aFINISHED"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func OrderedIntArrayPermutationUtil__s_getInstance_0() int64 {
    OrderedIntArrayPermutationUtil__clinit()
        return OrderedIntArrayPermutationUtil__sget_instance()
    return 0
    return 0
}
func OrderedIntArrayPermutationUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    OrderedIntArrayPermutationUtil__initFields(this)
    return 0
    return 0
}
func OrderedIntArrayPermutationUtil__new_0() int64 {
    OrderedIntArrayPermutationUtil__clinit()
    var this int64 = jnew(jcid_OrderedIntArrayPermutationUtil, jsize_OrderedIntArrayPermutationUtil)
    _ = this
    OrderedIntArrayPermutationUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func OrderedIntArrayPermutationUtil__m_getNext_1__pA(this int64, p_data int64) int64 {
    var l_data int64 = p_data
    _ = l_data
        var l_length int64 = jr_alen(l_data)
        _ = l_length
        var l_i int64 = ji(l_length - 1)
        _ = l_i
        for jt(jb(jr_aget(l_data, ji(l_i - 1)) >= jr_aget(l_data, l_i))) {
            l_i = ji(l_i - 1)
        }
        if (jexc != 0) {
    return 0
    }
        var l_j int64 = l_length
        _ = l_j
        for jt(jb(jr_aget(l_data, ji(l_j - 1)) <= jr_aget(l_data, ji(l_i - 1)))) {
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
func OrderedIntArrayPermutationUtil__m_swap_3__pAII(this int64, p_data int64, p_a int64, p_b int64) int64 {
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
func OrderedIntArrayPermutationUtil__m_factorial_1__pI(this int64, p_dataLength int64) int64 {
    var l_dataLength int64 = p_dataLength
    _ = l_dataLength
        var l_temp int64 = 1
        _ = l_temp
        if jt(jb(l_dataLength > 1)) {
            {
                var l_i int64 = 1
            _ = l_i
                var jfirst_N67690 bool = true
_ = jfirst_N67690
                for {
                    if (!jfirst_N67690) {
                        l_i = ji(l_i + 1)
                    }
                    jfirst_N67690 = false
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
func OrderedIntArrayPermutationUtil__m_generate_2__pAO(this int64, p_data int64, p_visitor int64) int64 {
    var l_data int64 = p_data
    _ = l_data
    var l_visitor int64 = p_visitor
    _ = l_visitor
        var l_iterations int64 = jm_factorial_1__hI(this, jr_alen(l_data))
        _ = l_iterations
        if (jexc != 0) {
    return 0
    }
        jr_print(OrderedIntArrayPermutationUtil__uget_TOTAL_ITERATIONS_TABLE(this))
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
            var jfirst_N67980 bool = true
_ = jfirst_N67980
            for {
                if (!jfirst_N67980) {
                    l_count = jladd(l_count, 1)
                }
                jfirst_N67980 = false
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
        jr_println(OrderedIntArrayPermutationUtil__uget_FINISHED(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func OrderedIntArrayPermutationUtil__s_main_1__pA(p_args int64) int64 {
    OrderedIntArrayPermutationUtil__clinit()
    var l_args int64 = p_args
    _ = l_args
        var l_TOTAL int64 = 3
        _ = l_TOTAL
        var l_data int64 = jr_newArray(l_TOTAL)
        _ = l_data
        if (jexc != 0) {
    return 0
    }
        {
            var l_i int64 = 0
        _ = l_i
            var jfirst_N68316 bool = true
_ = jfirst_N68316
            for {
                if (!jfirst_N68316) {
                    l_i = ji(l_i + 1)
                }
                jfirst_N68316 = false
                if (!jt(jb(l_i < l_TOTAL))) {
                    break
                }
            jr_aset(l_data, l_i, l_i)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        var l_permutationVisitor int64 = IntPermutationVisitor__new_1(l_data)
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
        jm_print_2__hAO(l_permutationVisitor, l_data, StringMaker__new_0())
        if (jexc != 0) {
    return 0
    }
        jm_generate_2__hAO(OrderedIntArrayPermutationUtil__s_getInstance_0(), l_data, l_permutationVisitor)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_8b9daf783a88 int64 = 0
var jls_349320056e12 int64 = 0
var jls_11314278cb9f int64 = 0

