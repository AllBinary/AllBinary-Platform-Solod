// Generated Code Do Not Modify
// jpackage org.allbinary.util

// jclass BasicArrayList extends Object
// jfield BasicArrayList arrayUtil objectArray currentIndex
var BasicArrayList__sinit int64 = 0
var BasicArrayList__sv_SIZE int64 = 0
func BasicArrayList__sget_SIZE() int64 {
    BasicArrayList__clinit()
    return BasicArrayList__sv_SIZE
    return 0
}
func BasicArrayList__sset_SIZE(v int64) int64 {
    BasicArrayList__clinit()
    BasicArrayList__sv_SIZE = v
    return v
    return 0
}
func BasicArrayList__clinit() int64 {
    if (BasicArrayList__sinit != 0) {
        return 0
    }
    BasicArrayList__sinit = 1
    Object__clinit()
    BasicArrayList__sv_SIZE = jr_literal(&jls_edaf6f36cab8, ", Size: ")
    return 0
    return 0
}
func BasicArrayList__initFields(this int64) int64 {
    BasicArrayList__uset_arrayUtil(this, ArrayUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    BasicArrayList__uset_currentIndex(this, 0)
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BasicArrayList__init_1(this int64, p_objectArray int64) int64 {
    var l_objectArray int64 = p_objectArray
    _ = l_objectArray
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    BasicArrayList__initFields(this)
        BasicArrayList__uset_objectArray(this, l_objectArray)
    return 0
    return 0
}
func BasicArrayList__new_1(p_objectArray int64) int64 {
    BasicArrayList__clinit()
    var this int64 = jnew(jcid_BasicArrayList, jsize_BasicArrayList)
    _ = this
    BasicArrayList__init_1(this, p_objectArray)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicArrayList__m_addAt_2__pIO(this int64, p_index int64, p_element int64) int64 {
    var l_index int64 = p_index
    _ = l_index
    var l_element int64 = p_element
    _ = l_element
        if jt(jb(jt(jb(l_index > BasicArrayList__uget_currentIndex(this))) || jt(jb(l_index < 0)))) {
            var l_stringBuffer int64 = StringMaker__new_0()
            _ = l_stringBuffer
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jgetf_INDEX_LABEL(CommonLabels__s_getInstance_0()))
            if (jexc != 0) {
    return 0
    }
            jm_appendint_1__hI(l_stringBuffer, l_index)
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hO(l_stringBuffer, BasicArrayList__sget_SIZE())
            if (jexc != 0) {
    return 0
    }
            jm_appendint_1__hI(l_stringBuffer, BasicArrayList__uget_currentIndex(this))
            if (jexc != 0) {
    return 0
    }
            jthrow(IndexOutOfBoundsException__new_1(jm_toString_0(l_stringBuffer)))
            if (jexc != 0) {
    return 0
    }
        }
        jm_ensureCapacity_1__hI(this, ji(BasicArrayList__uget_currentIndex(this) + 1))
        if (jexc != 0) {
    return 0
    }
        jr_arraycopy(BasicArrayList__uget_objectArray(this), l_index, BasicArrayList__uget_objectArray(this), ji(l_index + 1), ji(BasicArrayList__uget_currentIndex(this) - l_index))
        if (jexc != 0) {
    return 0
    }
        jr_aset(BasicArrayList__uget_objectArray(this), l_index, l_element)
        if (jexc != 0) {
    return 0
    }
        BasicArrayList__uset_currentIndex(this, ji(BasicArrayList__uget_currentIndex(this) + 1))
    return 0
    return 0
}
func BasicArrayList__m_add_1__pO(this int64, p_anyType int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
        jm_ensureCapacity_1__hI(this, ji(BasicArrayList__uget_currentIndex(this) + 1))
        if (jexc != 0) {
    return 0
    }
        jr_aset(BasicArrayList__uget_objectArray(this), ji(BasicArrayList__uset_currentIndex(this, ji(BasicArrayList__uget_currentIndex(this) + 1)) - 1), l_anyType)
        if (jexc != 0) {
    return 0
    }
        return 1
    return 0
    return 0
}
func BasicArrayList__m_removeAt_1__pI(this int64, p_index int64) int64 {
    var l_index int64 = p_index
    _ = l_index
        if jt(jb(l_index >= BasicArrayList__uget_currentIndex(this))) {
            var l_stringBuffer int64 = StringMaker__new_0()
            _ = l_stringBuffer
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jgetf_INDEX_LABEL(CommonLabels__s_getInstance_0()))
            if (jexc != 0) {
    return 0
    }
            jm_appendint_1__hI(l_stringBuffer, l_index)
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hO(l_stringBuffer, BasicArrayList__sget_SIZE())
            if (jexc != 0) {
    return 0
    }
            jm_appendint_1__hI(l_stringBuffer, BasicArrayList__uget_currentIndex(this))
            if (jexc != 0) {
    return 0
    }
            jthrow(IndexOutOfBoundsException__new_1(jm_toString_0(l_stringBuffer)))
            if (jexc != 0) {
    return 0
    }
        }
        var l_oldValue int64 = jr_aget(BasicArrayList__uget_objectArray(this), l_index)
        _ = l_oldValue
        if (jexc != 0) {
    return 0
    }
        var l_numMoved int64 = ji(ji(BasicArrayList__uget_currentIndex(this) - l_index) - 1)
        _ = l_numMoved
        if jt(jb(l_numMoved > 0)) {
            jr_arraycopy(BasicArrayList__uget_objectArray(this), ji(l_index + 1), BasicArrayList__uget_objectArray(this), l_index, l_numMoved)
            if (jexc != 0) {
    return 0
    }
        }
        jr_aset(BasicArrayList__uget_objectArray(this), BasicArrayList__uset_currentIndex(this, ji(BasicArrayList__uget_currentIndex(this) - 1)), 0)
        if (jexc != 0) {
    return 0
    }
        return l_oldValue
    return 0
    return 0
}
func BasicArrayList__m_remove_1__pO(this int64, p_anyType int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
        if jt(jb(l_anyType == 0)) {
            {
                var l_index int64 = 0
            _ = l_index
                var jfirst_N68532 bool = true
_ = jfirst_N68532
                for {
                    if (!jfirst_N68532) {
                        l_index = ji(l_index + 1)
                    }
                    jfirst_N68532 = false
                    if (!jt(jb(l_index < BasicArrayList__uget_currentIndex(this)))) {
                        break
                    }
                if jt(jb(jr_aget(BasicArrayList__uget_objectArray(this), l_index) == 0)) {
                    var l_numMoved int64 = ji(ji(BasicArrayList__uget_currentIndex(this) - l_index) - 1)
                    _ = l_numMoved
                    if jt(jb(l_numMoved > 0)) {
                        jr_arraycopy(BasicArrayList__uget_objectArray(this), ji(l_index + 1), BasicArrayList__uget_objectArray(this), l_index, l_numMoved)
                        if (jexc != 0) {
    break
    }
                    }
                    jr_aset(BasicArrayList__uget_objectArray(this), BasicArrayList__uset_currentIndex(this, ji(BasicArrayList__uget_currentIndex(this) - 1)), 0)
                    if (jexc != 0) {
    break
    }
                    return 1
                }
                }
            }
            if (jexc != 0) {
    return 0
    }
        } else {
            {
                var l_index int64 = 0
            _ = l_index
                var jfirst_N68130 bool = true
_ = jfirst_N68130
                for {
                    if (!jfirst_N68130) {
                        l_index = ji(l_index + 1)
                    }
                    jfirst_N68130 = false
                    if (!jt(jb(l_index < BasicArrayList__uget_currentIndex(this)))) {
                        break
                    }
                if jt(jb(jt(jb(l_anyType == jr_aget(BasicArrayList__uget_objectArray(this), l_index))) || jt(jm_equals_1__hO(l_anyType, jr_aget(BasicArrayList__uget_objectArray(this), l_index))))) {
                    var l_numMoved int64 = ji(ji(BasicArrayList__uget_currentIndex(this) - l_index) - 1)
                    _ = l_numMoved
                    if jt(jb(l_numMoved > 0)) {
                        jr_arraycopy(BasicArrayList__uget_objectArray(this), ji(l_index + 1), BasicArrayList__uget_objectArray(this), l_index, l_numMoved)
                        if (jexc != 0) {
    break
    }
                    }
                    jr_aset(BasicArrayList__uget_objectArray(this), BasicArrayList__uset_currentIndex(this, ji(BasicArrayList__uget_currentIndex(this) - 1)), 0)
                    if (jexc != 0) {
    break
    }
                    return 1
                }
                }
            }
            if (jexc != 0) {
    return 0
    }
        }
        return 0
    return 0
    return 0
}
func BasicArrayList__m_removeAll2_1__pO(this int64, p_list int64) int64 {
    var l_list int64 = p_list
    _ = l_list
        var l_result int64 = 1
        _ = l_result
        var l_size int64 = jm_size_0(l_list)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N69019 bool = true
_ = jfirst_N69019
            for {
                if (!jfirst_N69019) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N69019 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            if jt(jm_remove_1__hO(this, jm_get_1__hI(l_list, l_index))) {
            } else {
                l_result = 0
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return l_result
    return 0
    return 0
}
func BasicArrayList__m_addAll2_1__pO(this int64, p_list int64) int64 {
    var l_list int64 = p_list
    _ = l_list
        jm_ensureCapacity_1__hU(this, ji(BasicArrayList__uget_currentIndex(this) + jgetf_currentIndex(l_list)))
        if (jexc != 0) {
    return 0
    }
        var l_listSize int64 = jgetf_currentIndex(l_list)
        _ = l_listSize
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N69334 bool = true
_ = jfirst_N69334
            for {
                if (!jfirst_N69334) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N69334 = false
                if (!jt(jb(l_index < l_listSize))) {
                    break
                }
            jr_aset(BasicArrayList__uget_objectArray(this), ji(BasicArrayList__uset_currentIndex(this, ji(BasicArrayList__uget_currentIndex(this) + 1)) - 1), jr_aget(jgetf_objectArray(l_list), l_index))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return 1
    return 0
    return 0
}
func BasicArrayList__m_addAllList_1__pO(this int64, p_list int64) int64 {
    var l_list int64 = p_list
    _ = l_list
        var l_newObjectArray int64 = jm_toArray_0(l_list)
        _ = l_newObjectArray
        if (jexc != 0) {
    return 0
    }
        return jm_addAll_1__hA__xAnyA(this, l_newObjectArray)
    return 0
    return 0
}
func BasicArrayList__m_addAll_1__pA(this int64, p_newObjectArray int64) int64 {
    var l_newObjectArray int64 = p_newObjectArray
    _ = l_newObjectArray
        var l_numSize int64 = jr_alen(l_newObjectArray)
        _ = l_numSize
        jm_ensureCapacity_1__hI(this, ji(BasicArrayList__uget_currentIndex(this) + l_numSize))
        if (jexc != 0) {
    return 0
    }
        jr_arraycopy(l_newObjectArray, 0, BasicArrayList__uget_objectArray(this), BasicArrayList__uget_currentIndex(this), l_numSize)
        if (jexc != 0) {
    return 0
    }
        BasicArrayList__uset_currentIndex(this, ji(BasicArrayList__uget_currentIndex(this) + l_numSize))
        return jb(l_numSize != 0)
    return 0
    return 0
}
func BasicArrayList__m_ensureCapacity_1__pI(this int64, p_minSize int64) int64 {
    var l_minSize int64 = p_minSize
    _ = l_minSize
        var l_oldCapacity int64 = jr_alen(BasicArrayList__uget_objectArray(this))
        _ = l_oldCapacity
        if jt(jb(l_minSize > l_oldCapacity)) {
            var l_newCapacity int64 = ji((jishr((ji(l_oldCapacity * 3)), 1)) + 1)
            _ = l_newCapacity
            if jt(jb(l_newCapacity < l_minSize)) {
                l_newCapacity = l_minSize
            }
            BasicArrayList__uset_objectArray(this, jm_copyOf_2__hAI(BasicArrayList__uget_arrayUtil(this), BasicArrayList__uget_objectArray(this), l_newCapacity))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func BasicArrayList__m_trimToSize_0(this int64) int64 {
        var l_oldCapacity int64 = jr_alen(BasicArrayList__uget_objectArray(this))
        _ = l_oldCapacity
        if jt(jb(BasicArrayList__uget_currentIndex(this) < l_oldCapacity)) {
            BasicArrayList__uset_objectArray(this, jm_copyOf_2__hAI(BasicArrayList__uget_arrayUtil(this), BasicArrayList__uget_objectArray(this), BasicArrayList__uget_currentIndex(this)))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func BasicArrayList__m_indexOf_1__pO(this int64, p_anyType int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
        if jt(jb(l_anyType == 0)) {
            {
                var l_i int64 = 0
            _ = l_i
                var jfirst_N70645 bool = true
_ = jfirst_N70645
                for {
                    if (!jfirst_N70645) {
                        l_i = ji(l_i + 1)
                    }
                    jfirst_N70645 = false
                    if (!jt(jb(l_i < BasicArrayList__uget_currentIndex(this)))) {
                        break
                    }
                if jt(jb(jr_aget(BasicArrayList__uget_objectArray(this), l_i) == 0)) {
                    return l_i
                }
                }
            }
            if (jexc != 0) {
    return 0
    }
        } else {
            {
                var l_i int64 = 0
            _ = l_i
                var jfirst_N70496 bool = true
_ = jfirst_N70496
                for {
                    if (!jfirst_N70496) {
                        l_i = ji(l_i + 1)
                    }
                    jfirst_N70496 = false
                    if (!jt(jb(l_i < BasicArrayList__uget_currentIndex(this)))) {
                        break
                    }
                if jt(jm_equals_1__hO(l_anyType, jr_aget(BasicArrayList__uget_objectArray(this), l_i))) {
                    return l_i
                }
                }
            }
            if (jexc != 0) {
    return 0
    }
        }
        return (-1)
    return 0
    return 0
}
func BasicArrayList__m_lastIndexOf_1__pO(this int64, p_anyType int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
        if jt(jb(l_anyType == 0)) {
            {
                var l_i int64 = ji(BasicArrayList__uget_currentIndex(this) - 1)
            _ = l_i
                var jfirst_N71038 bool = true
_ = jfirst_N71038
                for {
                    if (!jfirst_N71038) {
                        l_i = ji(l_i - 1)
                    }
                    jfirst_N71038 = false
                    if (!jt(jb(l_i >= 0))) {
                        break
                    }
                if jt(jb(jr_aget(BasicArrayList__uget_objectArray(this), l_i) == 0)) {
                    return l_i
                }
                }
            }
            if (jexc != 0) {
    return 0
    }
        } else {
            {
                var l_i int64 = ji(BasicArrayList__uget_currentIndex(this) - 1)
            _ = l_i
                var jfirst_N70880 bool = true
_ = jfirst_N70880
                for {
                    if (!jfirst_N70880) {
                        l_i = ji(l_i - 1)
                    }
                    jfirst_N70880 = false
                    if (!jt(jb(l_i >= 0))) {
                        break
                    }
                if jt(jm_equals_1__hO(l_anyType, jr_aget(BasicArrayList__uget_objectArray(this), l_i))) {
                    return l_i
                }
                }
            }
            if (jexc != 0) {
    return 0
    }
        }
        return (-1)
    return 0
    return 0
}
func BasicArrayList__m_get_1__pI(this int64, p_index int64) int64 {
    var l_index int64 = p_index
    _ = l_index
        if jt(jb(l_index >= BasicArrayList__uget_currentIndex(this))) {
            var l_stringBuffer int64 = StringMaker__new_0()
            _ = l_stringBuffer
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jgetf_INDEX_LABEL(CommonLabels__s_getInstance_0()))
            if (jexc != 0) {
    return 0
    }
            jm_appendint_1__hI(l_stringBuffer, l_index)
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hO(l_stringBuffer, BasicArrayList__sget_SIZE())
            if (jexc != 0) {
    return 0
    }
            jm_appendint_1__hI(l_stringBuffer, BasicArrayList__uget_currentIndex(this))
            if (jexc != 0) {
    return 0
    }
            jthrow(IndexOutOfBoundsException__new_1(jm_toString_0(l_stringBuffer)))
            if (jexc != 0) {
    return 0
    }
        }
        return jr_aget(BasicArrayList__uget_objectArray(this), l_index)
    return 0
    return 0
}
func BasicArrayList__m_set_2__pIO(this int64, p_index int64, p_element int64) int64 {
    var l_index int64 = p_index
    _ = l_index
    var l_element int64 = p_element
    _ = l_element
        if jt(jb(l_index >= BasicArrayList__uget_currentIndex(this))) {
            var l_stringBuffer int64 = StringMaker__new_0()
            _ = l_stringBuffer
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jgetf_INDEX_LABEL(CommonLabels__s_getInstance_0()))
            if (jexc != 0) {
    return 0
    }
            jm_appendint_1__hI(l_stringBuffer, l_index)
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hO(l_stringBuffer, BasicArrayList__sget_SIZE())
            if (jexc != 0) {
    return 0
    }
            jm_appendint_1__hI(l_stringBuffer, BasicArrayList__uget_currentIndex(this))
            if (jexc != 0) {
    return 0
    }
            jthrow(IndexOutOfBoundsException__new_1(jm_toString_0(l_stringBuffer)))
            if (jexc != 0) {
    return 0
    }
        }
        var l_oldValue int64 = jr_aget(BasicArrayList__uget_objectArray(this), l_index)
        _ = l_oldValue
        if (jexc != 0) {
    return 0
    }
        jr_aset(BasicArrayList__uget_objectArray(this), l_index, l_element)
        if (jexc != 0) {
    return 0
    }
        return l_oldValue
    return 0
    return 0
}
func BasicArrayList__m_clear_0(this int64) int64 {
        {
            var l_i int64 = 0
        _ = l_i
            var jfirst_N72080 bool = true
_ = jfirst_N72080
            for {
                if (!jfirst_N72080) {
                    l_i = ji(l_i + 1)
                }
                jfirst_N72080 = false
                if (!jt(jb(l_i < BasicArrayList__uget_currentIndex(this)))) {
                    break
                }
            jr_aset(BasicArrayList__uget_objectArray(this), l_i, 0)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        BasicArrayList__uset_currentIndex(this, 0)
    return 0
    return 0
}
func BasicArrayList__m_size_0(this int64) int64 {
        return BasicArrayList__uget_currentIndex(this)
    return 0
    return 0
}
func BasicArrayList__m_isEmpty_0(this int64) int64 {
        return jb(BasicArrayList__uget_currentIndex(this) == 0)
    return 0
    return 0
}
func BasicArrayList__m_contains_1__pO(this int64, p_anyType int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
        return jb(jm_indexOf_1__hO__xAny(this, l_anyType) >= 0)
    return 0
    return 0
}
func BasicArrayList__m_toArray_0(this int64) int64 {
        return jm_copyOf_2__hAI(BasicArrayList__uget_arrayUtil(this), BasicArrayList__uget_objectArray(this), BasicArrayList__uget_currentIndex(this))
    return 0
    return 0
}
func BasicArrayList__m_toArrayType_1__pA(this int64, p_objectArray int64) int64 {
    var l_objectArray int64 = p_objectArray
    _ = l_objectArray
        if jt(jb(jr_alen(l_objectArray) < BasicArrayList__uget_currentIndex(this))) {
            return jm_copyOfType_3__hAIU(BasicArrayList__uget_arrayUtil(this), BasicArrayList__uget_objectArray(this), BasicArrayList__uget_currentIndex(this), jr_classObject(jclass(l_objectArray)))
        }
        jr_arraycopy(BasicArrayList__uget_objectArray(this), 0, l_objectArray, 0, BasicArrayList__uget_currentIndex(this))
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jr_alen(l_objectArray) > BasicArrayList__uget_currentIndex(this))) {
            jr_aset(l_objectArray, BasicArrayList__uget_currentIndex(this), 0)
            if (jexc != 0) {
    return 0
    }
        }
        return l_objectArray
    return 0
    return 0
}
func BasicArrayList__m_clone_0(this int64) int64 {
        var l_size int64 = jm_size_0(this)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        var l_list int64 = BasicArrayListS__new_1(l_size)
        _ = l_list
        if (jexc != 0) {
    return 0
    }
        var l_anyType int64 = 0
        _ = l_anyType
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N73019 bool = true
_ = jfirst_N73019
            for {
                if (!jfirst_N73019) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N73019 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_anyType = jr_aget(BasicArrayList__uget_objectArray(this), l_index)
            if (jexc != 0) {
    break
    }
            jm_add_1__hO__xAny(l_list, l_anyType)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return l_list
    return 0
    return 0
}
func BasicArrayList__m_toString_0(this int64) int64 {
        var l_COMMA_SEP int64 = jgetf_COMMA_SEP(CommonSeps__s_getInstance_0())
        _ = l_COMMA_SEP
        if (jexc != 0) {
    return 0
    }
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N73321 bool = true
_ = jfirst_N73321
            for {
                if (!jfirst_N73321) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N73321 = false
                if (!jt(jb(l_index < BasicArrayList__uget_currentIndex(this)))) {
                    break
                }
            jm_append_1__hS(l_stringBuffer, jm_toString_0(jr_aget(BasicArrayList__uget_objectArray(this), l_index)))
            if (jexc != 0) {
    break
    }
            jm_append_1__hS(l_stringBuffer, l_COMMA_SEP)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
var jls_edaf6f36cab8 int64 = 0

