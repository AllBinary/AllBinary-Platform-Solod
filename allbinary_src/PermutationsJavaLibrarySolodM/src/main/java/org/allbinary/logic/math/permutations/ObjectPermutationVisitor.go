// Generated Code Do Not Modify
// jpackage org.allbinary.logic.math.permutations

// jclass ObjectPermutationVisitor extends Visitor
// jfield ObjectPermutationVisitor data stringBuilder
var ObjectPermutationVisitor__sinit int64 = 0
func ObjectPermutationVisitor__clinit() int64 {
    if (ObjectPermutationVisitor__sinit != 0) {
        return 0
    }
    ObjectPermutationVisitor__sinit = 1
    Visitor__clinit()
    return 0
    return 0
}
func ObjectPermutationVisitor__initFields(this int64) int64 {
    ObjectPermutationVisitor__uset_stringBuilder(this, StringMaker__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ObjectPermutationVisitor__init_1(this int64, p_data int64) int64 {
    var l_data int64 = p_data
    _ = l_data
    Visitor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    ObjectPermutationVisitor__initFields(this)
        ObjectPermutationVisitor__uset_data(this, l_data)
    return 0
    return 0
}
func ObjectPermutationVisitor__new_1(p_data int64) int64 {
    ObjectPermutationVisitor__clinit()
    var this int64 = jnew(jcid_ObjectPermutationVisitor, jsize_ObjectPermutationVisitor)
    _ = this
    ObjectPermutationVisitor__init_1(this, p_data)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ObjectPermutationVisitor__m_visit_1__pO(this int64, p_anyType int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
        jm_delete_2__hII(ObjectPermutationVisitor__uget_stringBuilder(this), 0, jm_length_0(ObjectPermutationVisitor__uget_stringBuilder(this)))
        if (jexc != 0) {
    return 0
    }
        jm_print_2__hAO(this, ObjectPermutationVisitor__uget_data(this), ObjectPermutationVisitor__uget_stringBuilder(this))
        if (jexc != 0) {
    return 0
    }
        return jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
    return 0
    return 0
}
func ObjectPermutationVisitor__m_print_1__pA(this int64, p_data int64) int64 {
    var l_data int64 = p_data
    _ = l_data
        var l_stringBuilder int64 = StringMaker__new_0()
        _ = l_stringBuilder
        if (jexc != 0) {
    return 0
    }
        jm_print_2__hAO(this, l_data, l_stringBuilder)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ObjectPermutationVisitor__m_print_2__pAO(this int64, p_data int64, p_stringBuilder int64) int64 {
    var l_data int64 = p_data
    _ = l_data
    var l_stringBuilder int64 = p_stringBuilder
    _ = l_stringBuilder
        var l_tsUtil int64 = TsUtil__s_getInstance_0()
        _ = l_tsUtil
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jr_alen(l_data)
        _ = l_size
        {
            var l_i int64 = 0
        _ = l_i
            var jfirst_N67577 bool = true
_ = jfirst_N67577
            for {
                if (!jfirst_N67577) {
                    l_i = ji(l_i + 1)
                }
                jfirst_N67577 = false
                if (!jt(jb(l_i < l_size))) {
                    break
                }
            jm_appendint_1__hI(l_stringBuilder, jm_hashCode_1__hO(l_tsUtil, jr_aget(l_data, l_i)))
            if (jexc != 0) {
    break
    }
            jm_append_1__hS(l_stringBuilder, jgetf_SPACE(CommonSeps__s_getInstance_0()))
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
    return 0
    return 0
}

