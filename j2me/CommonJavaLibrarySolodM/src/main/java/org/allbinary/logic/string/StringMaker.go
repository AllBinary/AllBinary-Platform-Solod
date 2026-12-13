// Generated Code Do Not Modify
// jpackage org.allbinary.logic.string

// jclass StringMaker extends Object
// jfield StringMaker charArray currentLength
var StringMaker__sinit int64 = 0
func StringMaker__clinit() int64 {
    if (StringMaker__sinit != 0) {
        return 0
    }
    StringMaker__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func StringMaker__initFields(this int64) int64 {
    return 0
    return 0
}
func StringMaker__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    StringMaker__initFields(this)
        StringMaker__uset_charArray(this, jr_newArray(20))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func StringMaker__new_0() int64 {
    StringMaker__clinit()
    var this int64 = jnew(jcid_StringMaker, jsize_StringMaker)
    _ = this
    StringMaker__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func StringMaker__m_append_1__pS(this int64, p_string int64) int64 {
    var l_string int64 = p_string
    _ = l_string
        var l_stringLength int64 = jm_length_0(l_string)
        _ = l_stringLength
        if (jexc != 0) {
    return 0
    }
        jm_ensureCapacity_1__hI(this, ji(StringMaker__uget_currentLength(this) + l_stringLength))
        if (jexc != 0) {
    return 0
    }
        jm_getChars_4__hIIAI(l_string, 0, l_stringLength, StringMaker__uget_charArray(this), StringMaker__uget_currentLength(this))
        if (jexc != 0) {
    return 0
    }
        StringMaker__uset_currentLength(this, ji(StringMaker__uget_currentLength(this) + l_stringLength))
        return this
    return 0
    return 0
}
func StringMaker__m_appendchar_1__pC(this int64, p_c int64) int64 {
    var l_c int64 = p_c
    _ = l_c
        jm_ensureCapacity_1__hI(this, ji(StringMaker__uget_currentLength(this) + 1))
        if (jexc != 0) {
    return 0
    }
        jr_aset(StringMaker__uget_charArray(this), ji(StringMaker__uset_currentLength(this, ji(StringMaker__uget_currentLength(this) + 1)) - 1), l_c)
        if (jexc != 0) {
    return 0
    }
        return this
    return 0
    return 0
}
func StringMaker__m_appendCharArray_3__pAII(this int64, p_charArray int64, p_start int64, p_end int64) int64 {
    var l_charArray int64 = p_charArray
    _ = l_charArray
    var l_start int64 = p_start
    _ = l_start
    var l_end int64 = p_end
    _ = l_end
        jm_ensureCapacity_1__hI(this, ji(StringMaker__uget_currentLength(this) + (ji(l_end - l_start))))
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = l_start
        _ = l_index
            var jfirst_N67312 bool = true
_ = jfirst_N67312
            for {
                if (!jfirst_N67312) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N67312 = false
                if (!jt(jb(l_index < l_end))) {
                    break
                }
            jr_aset(StringMaker__uget_charArray(this), ji(StringMaker__uset_currentLength(this, ji(StringMaker__uget_currentLength(this) + 1)) - 1), jr_aget(l_charArray, l_index))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return this
    return 0
    return 0
}
func StringMaker__m_appendbyte_1__pI(this int64, p_b int64) int64 {
    var l_b int64 = p_b
    _ = l_b
        jm_append_1__hS(this, jr_strOfLong(l_b))
        if (jexc != 0) {
    return 0
    }
        return this
    return 0
    return 0
}
func StringMaker__m_appendshort_1__pI(this int64, p_b int64) int64 {
    var l_b int64 = p_b
    _ = l_b
        jm_append_1__hS(this, jr_strOfLong(l_b))
        if (jexc != 0) {
    return 0
    }
        return this
    return 0
    return 0
}
func StringMaker__m_appendint_1__pI(this int64, p_i int64) int64 {
    var l_i int64 = p_i
    _ = l_i
        jm_append_1__hS(this, jr_strOfLong(l_i))
        if (jexc != 0) {
    return 0
    }
        return this
    return 0
    return 0
}
func StringMaker__m_appendlong_1__pL(this int64, p_l int64) int64 {
    var l_l int64 = p_l
    _ = l_l
        jm_append_1__hS(this, jr_strOfLong(l_l))
        if (jexc != 0) {
    return 0
    }
        return this
    return 0
    return 0
}
func StringMaker__m_appendfloat_1__pD(this int64, p_f int64) int64 {
    var l_f int64 = p_f
    _ = l_f
        jm_append_1__hS(this, jr_strOfFloat(l_f))
        if (jexc != 0) {
    return 0
    }
        return this
    return 0
    return 0
}
func StringMaker__m_appendboolean_1__pZ(this int64, p_bool int64) int64 {
    var l_bool int64 = p_bool
    _ = l_bool
        if jt(l_bool) {
            jm_ensureCapacity_1__hI(this, ji(StringMaker__uget_currentLength(this) + 4))
            if (jexc != 0) {
    return 0
    }
            jr_aset(StringMaker__uget_charArray(this), ji(StringMaker__uset_currentLength(this, ji(StringMaker__uget_currentLength(this) + 1)) - 1), 116)
            if (jexc != 0) {
    return 0
    }
            jr_aset(StringMaker__uget_charArray(this), ji(StringMaker__uset_currentLength(this, ji(StringMaker__uget_currentLength(this) + 1)) - 1), 114)
            if (jexc != 0) {
    return 0
    }
            jr_aset(StringMaker__uget_charArray(this), ji(StringMaker__uset_currentLength(this, ji(StringMaker__uget_currentLength(this) + 1)) - 1), 117)
            if (jexc != 0) {
    return 0
    }
            jr_aset(StringMaker__uget_charArray(this), ji(StringMaker__uset_currentLength(this, ji(StringMaker__uget_currentLength(this) + 1)) - 1), 101)
            if (jexc != 0) {
    return 0
    }
        } else {
            jm_ensureCapacity_1__hI(this, ji(StringMaker__uget_currentLength(this) + 5))
            if (jexc != 0) {
    return 0
    }
            jr_aset(StringMaker__uget_charArray(this), ji(StringMaker__uset_currentLength(this, ji(StringMaker__uget_currentLength(this) + 1)) - 1), 102)
            if (jexc != 0) {
    return 0
    }
            jr_aset(StringMaker__uget_charArray(this), ji(StringMaker__uset_currentLength(this, ji(StringMaker__uget_currentLength(this) + 1)) - 1), 97)
            if (jexc != 0) {
    return 0
    }
            jr_aset(StringMaker__uget_charArray(this), ji(StringMaker__uset_currentLength(this, ji(StringMaker__uget_currentLength(this) + 1)) - 1), 108)
            if (jexc != 0) {
    return 0
    }
            jr_aset(StringMaker__uget_charArray(this), ji(StringMaker__uset_currentLength(this, ji(StringMaker__uget_currentLength(this) + 1)) - 1), 115)
            if (jexc != 0) {
    return 0
    }
            jr_aset(StringMaker__uget_charArray(this), ji(StringMaker__uset_currentLength(this, ji(StringMaker__uget_currentLength(this) + 1)) - 1), 101)
            if (jexc != 0) {
    return 0
    }
        }
        return this
    return 0
    return 0
}
func StringMaker__m_ensureCapacity_1__pI(this int64, p_minSize int64) int64 {
    var l_minSize int64 = p_minSize
    _ = l_minSize
        var l_oldCapacity int64 = jr_alen(StringMaker__uget_charArray(this))
        _ = l_oldCapacity
        if jt(jb(l_minSize > l_oldCapacity)) {
            var l_newCapacity int64 = ji(l_oldCapacity * 3)
            _ = l_newCapacity
            if jt(jb(l_newCapacity < l_minSize)) {
                l_newCapacity = l_minSize
            }
            var l_copy int64 = jr_newArray(l_newCapacity)
            _ = l_copy
            if (jexc != 0) {
    return 0
    }
            var l_min int64 = jm_min_2__hII(this, jr_alen(StringMaker__uget_charArray(this)), l_newCapacity)
            _ = l_min
            if (jexc != 0) {
    return 0
    }
            jr_arraycopy(StringMaker__uget_charArray(this), 0, l_copy, 0, l_min)
            if (jexc != 0) {
    return 0
    }
            StringMaker__uset_charArray(this, l_copy)
        }
    return 0
    return 0
}
func StringMaker__m_min_2__pII(this int64, p_value int64, p_value2 int64) int64 {
    var l_value int64 = p_value
    _ = l_value
    var l_value2 int64 = p_value2
    _ = l_value2
        var jif_N69180 int64 = 0
    if jt((jb(l_value <= l_value2))) {
    jif_N69180 = l_value
    } else {
    jif_N69180 = l_value2
    }
    return jif_N69180
    return 0
    return 0
}
func StringMaker__m_delete_2__pII(this int64, p_start int64, p_end int64) int64 {
    var l_start int64 = p_start
    _ = l_start
    var l_end int64 = p_end
    _ = l_end
        StringMaker__uset_currentLength(this, ji(StringMaker__uget_currentLength(this) - (ji(l_end - l_start))))
        return this
    return 0
    return 0
}
func StringMaker__m_length_0(this int64) int64 {
        return StringMaker__uget_currentLength(this)
    return 0
    return 0
}
func StringMaker__m_toString_0(this int64) int64 {
        return jr_newString3(StringMaker__uget_charArray(this), 0, StringMaker__uget_currentLength(this))
    return 0
    return 0
}

