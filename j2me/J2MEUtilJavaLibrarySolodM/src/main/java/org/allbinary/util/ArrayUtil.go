// Generated Code Do Not Modify
// jpackage org.allbinary.util

// jclass ArrayUtil extends Object
// jfield ArrayUtil mathUtil
var ArrayUtil__sinit int64 = 0
var ArrayUtil__sv_instance int64 = 0
func ArrayUtil__sget_instance() int64 {
    ArrayUtil__clinit()
    return ArrayUtil__sv_instance
    return 0
}
func ArrayUtil__sset_instance(v int64) int64 {
    ArrayUtil__clinit()
    ArrayUtil__sv_instance = v
    return v
    return 0
}
func ArrayUtil__clinit() int64 {
    if (ArrayUtil__sinit != 0) {
        return 0
    }
    ArrayUtil__sinit = 1
    Object__clinit()
    ArrayUtil__sv_instance = ArrayUtil__new_0()
    return 0
    return 0
}
func ArrayUtil__initFields(this int64) int64 {
    ArrayUtil__uset_mathUtil(this, MathUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ArrayUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return ArrayUtil__initFields(this)
    return 0
}
func ArrayUtil__new_0() int64 {
    ArrayUtil__clinit()
    var this int64 = jnew(jcid_ArrayUtil, jsize_ArrayUtil)
    _ = this
    ArrayUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ArrayUtil__s_getInstance_0() int64 {
    ArrayUtil__clinit()
        return ArrayUtil__sget_instance()
    return 0
    return 0
}
func ArrayUtil__m_copyOf_2__pAI(this int64, p_original int64, p_newLength int64) int64 {
    var l_original int64 = p_original
    _ = l_original
    var l_newLength int64 = p_newLength
    _ = l_newLength
        return jm_copyOfType_3__hAIU(this, l_original, l_newLength, jr_classObject(jclass(l_original)))
    return 0
    return 0
}
func ArrayUtil__m_copyOfType_3__pAIO(this int64, p_original int64, p_newLength int64, p_newType int64) int64 {
    var l_original int64 = p_original
    _ = l_original
    var l_newLength int64 = p_newLength
    _ = l_newLength
    var l_newType int64 = p_newType
    _ = l_newType
        var l_copy int64 = jr_newArray(l_newLength)
        _ = l_copy
        if (jexc != 0) {
    return 0
    }
        jr_arraycopy(l_original, 0, l_copy, 0, jm_min_2__hII(ArrayUtil__uget_mathUtil(this), jr_alen(l_original), l_newLength))
        if (jexc != 0) {
    return 0
    }
        return l_copy
    return 0
    return 0
}
func ArrayUtil__m_copyOfbyte_2__pAI(this int64, p_original int64, p_newLength int64) int64 {
    var l_original int64 = p_original
    _ = l_original
    var l_newLength int64 = p_newLength
    _ = l_newLength
        var l_copy int64 = jr_newArray(l_newLength)
        _ = l_copy
        if (jexc != 0) {
    return 0
    }
        jr_arraycopy(l_original, 0, l_copy, 0, jm_min_2__hII(ArrayUtil__uget_mathUtil(this), jr_alen(l_original), l_newLength))
        if (jexc != 0) {
    return 0
    }
        return l_copy
    return 0
    return 0
}
func ArrayUtil__m_copyOfshort_2__pAI(this int64, p_original int64, p_newLength int64) int64 {
    var l_original int64 = p_original
    _ = l_original
    var l_newLength int64 = p_newLength
    _ = l_newLength
        var l_copy int64 = jr_newArray(l_newLength)
        _ = l_copy
        if (jexc != 0) {
    return 0
    }
        jr_arraycopy(l_original, 0, l_copy, 0, jm_min_2__hII(ArrayUtil__uget_mathUtil(this), jr_alen(l_original), l_newLength))
        if (jexc != 0) {
    return 0
    }
        return l_copy
    return 0
    return 0
}
func ArrayUtil__m_copyOfint_2__pAI(this int64, p_original int64, p_newLength int64) int64 {
    var l_original int64 = p_original
    _ = l_original
    var l_newLength int64 = p_newLength
    _ = l_newLength
        var l_copy int64 = jr_newArray(l_newLength)
        _ = l_copy
        if (jexc != 0) {
    return 0
    }
        jr_arraycopy(l_original, 0, l_copy, 0, jm_min_2__hII(ArrayUtil__uget_mathUtil(this), jr_alen(l_original), l_newLength))
        if (jexc != 0) {
    return 0
    }
        return l_copy
    return 0
    return 0
}
func ArrayUtil__m_copyOflong_2__pAI(this int64, p_original int64, p_newLength int64) int64 {
    var l_original int64 = p_original
    _ = l_original
    var l_newLength int64 = p_newLength
    _ = l_newLength
        var l_copy int64 = jr_newArray(l_newLength)
        _ = l_copy
        if (jexc != 0) {
    return 0
    }
        jr_arraycopy(l_original, 0, l_copy, 0, jm_min_2__hII(ArrayUtil__uget_mathUtil(this), jr_alen(l_original), l_newLength))
        if (jexc != 0) {
    return 0
    }
        return l_copy
    return 0
    return 0
}
func ArrayUtil__m_copyOfchar_2__pAI(this int64, p_original int64, p_newLength int64) int64 {
    var l_original int64 = p_original
    _ = l_original
    var l_newLength int64 = p_newLength
    _ = l_newLength
        var l_copy int64 = jr_newArray(l_newLength)
        _ = l_copy
        if (jexc != 0) {
    return 0
    }
        jr_arraycopy(l_original, 0, l_copy, 0, jm_min_2__hII(ArrayUtil__uget_mathUtil(this), jr_alen(l_original), l_newLength))
        if (jexc != 0) {
    return 0
    }
        return l_copy
    return 0
    return 0
}
func ArrayUtil__m_copyOffloat_2__pAI(this int64, p_original int64, p_newLength int64) int64 {
    var l_original int64 = p_original
    _ = l_original
    var l_newLength int64 = p_newLength
    _ = l_newLength
        var l_copy int64 = jr_newArray(l_newLength)
        _ = l_copy
        if (jexc != 0) {
    return 0
    }
        jr_arraycopy(l_original, 0, l_copy, 0, jm_min_2__hII(ArrayUtil__uget_mathUtil(this), jr_alen(l_original), l_newLength))
        if (jexc != 0) {
    return 0
    }
        return l_copy
    return 0
    return 0
}
func ArrayUtil__m_copyOfdouble_2__pAI(this int64, p_original int64, p_newLength int64) int64 {
    var l_original int64 = p_original
    _ = l_original
    var l_newLength int64 = p_newLength
    _ = l_newLength
        var l_copy int64 = jr_newArray(l_newLength)
        _ = l_copy
        if (jexc != 0) {
    return 0
    }
        jr_arraycopy(l_original, 0, l_copy, 0, jm_min_2__hII(ArrayUtil__uget_mathUtil(this), jr_alen(l_original), l_newLength))
        if (jexc != 0) {
    return 0
    }
        return l_copy
    return 0
    return 0
}
func ArrayUtil__m_copyOfboolean_2__pAI(this int64, p_original int64, p_newLength int64) int64 {
    var l_original int64 = p_original
    _ = l_original
    var l_newLength int64 = p_newLength
    _ = l_newLength
        var l_copy int64 = jr_newArray(l_newLength)
        _ = l_copy
        if (jexc != 0) {
    return 0
    }
        jr_arraycopy(l_original, 0, l_copy, 0, jm_min_2__hII(ArrayUtil__uget_mathUtil(this), jr_alen(l_original), l_newLength))
        if (jexc != 0) {
    return 0
    }
        return l_copy
    return 0
    return 0
}
func ArrayUtil__m_reverse_1__pA(this int64, p_intArray int64) int64 {
    var l_intArray int64 = p_intArray
    _ = l_intArray
        var l_length int64 = ji(jr_alen(l_intArray) - 1)
        _ = l_length
        var l_temp int64 = 0
        _ = l_temp
        var l_size int64 = jidiv(l_length, 2)
        _ = l_size
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N69027 bool = true
_ = jfirst_N69027
            for {
                if (!jfirst_N69027) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N69027 = false
                if (!jt(jb(l_index <= l_size))) {
                    break
                }
            l_temp = jr_aget(l_intArray, l_index)
            if (jexc != 0) {
    break
    }
            jr_aset(l_intArray, l_index, jr_aget(l_intArray, ji(l_length - l_index)))
            if (jexc != 0) {
    break
    }
            jr_aset(l_intArray, ji(l_length - l_index), l_temp)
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
func ArrayUtil__m_flip_3__pAII(this int64, p_intArray int64, p_width int64, p_height int64) int64 {
    var l_intArray int64 = p_intArray
    _ = l_intArray
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
        var l_length int64 = ji(l_height - 1)
        _ = l_length
        var l_temp int64 = 0
        _ = l_temp
        var l_index int64 = 0
        _ = l_index
        var l_rowIndex int64 = 0
        _ = l_rowIndex
        {
            var l_y int64 = 0
        _ = l_y
            var jfirst_N69430 bool = true
_ = jfirst_N69430
            for {
                if (!jfirst_N69430) {
                    l_y = ji(l_y + 1)
                }
                jfirst_N69430 = false
                if (!jt(jb(l_y <= jidiv(l_length, 2)))) {
                    break
                }
            {
                var l_x int64 = 0
            _ = l_x
                var jfirst_N69438 bool = true
_ = jfirst_N69438
                for {
                    if (!jfirst_N69438) {
                        l_x = ji(l_x + 1)
                    }
                    jfirst_N69438 = false
                    if (!jt(jb(l_x < l_width))) {
                        break
                    }
                l_rowIndex = (ji((ji(l_length - l_y)) * l_width))
                l_index = ji(l_x + (ji(l_y * l_width)))
                l_temp = jr_aget(l_intArray, l_index)
                if (jexc != 0) {
    break
    }
                jr_aset(l_intArray, l_index, jr_aget(l_intArray, ji(l_rowIndex + l_x)))
                if (jexc != 0) {
    break
    }
                jr_aset(l_intArray, ji(l_rowIndex + l_x), l_temp)
                if (jexc != 0) {
    break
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
    return 0
    return 0
}
func ArrayUtil__m_toStringFromTwoDimensionaArray_1__pA(this int64, p_twoDimensionalIntArray int64) int64 {
    var l_twoDimensionalIntArray int64 = p_twoDimensionalIntArray
    _ = l_twoDimensionalIntArray
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        var l_commonSeps int64 = CommonSeps__s_getInstance_0()
        _ = l_commonSeps
        if (jexc != 0) {
    return 0
    }
        var l_endIndex int64 = jr_alen(l_twoDimensionalIntArray)
        _ = l_endIndex
        var l_endIndex2 int64 = jr_alen(jr_aget(l_twoDimensionalIntArray, 0))
        _ = l_endIndex2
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
                if (!jt(jb(l_index < l_endIndex))) {
                    break
                }
            jm_append_1__hS(l_stringBuffer, jgetf_BRACE_OPEN(l_commonSeps))
            if (jexc != 0) {
    break
    }
            {
                var l_index2 int64 = 0
            _ = l_index2
                var jfirst_N70197 bool = true
_ = jfirst_N70197
                for {
                    if (!jfirst_N70197) {
                        l_index2 = ji(l_index2 + 1)
                    }
                    jfirst_N70197 = false
                    if (!jt(jb(l_index2 < l_endIndex2))) {
                        break
                    }
                jm_appendint_1__hU(l_stringBuffer, ji(jr_aget(jr_aget(l_twoDimensionalIntArray, l_index), l_index2)))
                if (jexc != 0) {
    break
    }
                jm_append_1__hS(l_stringBuffer, jgetf_COMMA_SEP(l_commonSeps))
                if (jexc != 0) {
    break
    }
                }
            }
            if (jexc != 0) {
    break
    }
            jm_append_1__hS(l_stringBuffer, jgetf_BRACE_CLOSE(l_commonSeps))
            if (jexc != 0) {
    break
    }
            jm_append_1__hS(l_stringBuffer, jgetf_NEW_LINE(l_commonSeps))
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
func ArrayUtil__m_toStringFromObjectArray_1__pA(this int64, p_objectArray int64) int64 {
    var l_objectArray int64 = p_objectArray
    _ = l_objectArray
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        var l_commonSeps int64 = CommonSeps__s_getInstance_0()
        _ = l_commonSeps
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N70699 bool = true
_ = jfirst_N70699
            for {
                if (!jfirst_N70699) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N70699 = false
                if (!jt(jb(l_index < jr_alen(l_objectArray)))) {
                    break
                }
            jm_append_1__hS(l_stringBuffer, jm_toString_1__hO(StringUtil__s_getInstance_0(), jr_aget(l_objectArray, l_index)))
            if (jexc != 0) {
    break
    }
            jm_append_1__hS(l_stringBuffer, jgetf_COMMA_SEP(l_commonSeps))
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
func ArrayUtil__m_toStringFromByteArray_1__pA(this int64, p_byteArray int64) int64 {
    var l_byteArray int64 = p_byteArray
    _ = l_byteArray
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        var l_commonSeps int64 = CommonSeps__s_getInstance_0()
        _ = l_commonSeps
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N71079 bool = true
_ = jfirst_N71079
            for {
                if (!jfirst_N71079) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N71079 = false
                if (!jt(jb(l_index < jr_alen(l_byteArray)))) {
                    break
                }
            jm_appendbyte_1__hI(l_stringBuffer, jr_aget(l_byteArray, l_index))
            if (jexc != 0) {
    break
    }
            jm_append_1__hS(l_stringBuffer, jgetf_COMMA_SEP(l_commonSeps))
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

