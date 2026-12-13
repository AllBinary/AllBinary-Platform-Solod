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
// jpackage org.allbinary.logic.system.security.crypt

// jclass DatabaseEncoder extends Object
var DatabaseEncoder__sinit int64 = 0
func DatabaseEncoder__clinit() int64 {
    if (DatabaseEncoder__sinit != 0) {
        return 0
    }
    DatabaseEncoder__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func DatabaseEncoder__initFields(this int64) int64 {
    return 0
    return 0
}
func DatabaseEncoder__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    DatabaseEncoder__initFields(this)
    return 0
    return 0
}
func DatabaseEncoder__new_0() int64 {
    DatabaseEncoder__clinit()
    var this int64 = jnew(jcid_DatabaseEncoder, jsize_DatabaseEncoder)
    _ = this
    DatabaseEncoder__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func DatabaseEncoder__s_encode_1__pA(p_value int64) int64 {
    DatabaseEncoder__clinit()
    var l_value int64 = p_value
    _ = l_value
        for {
            var l_array int64 = l_value
            _ = l_array
            var l_stringBuffer int64 = StringMaker__new_0()
            _ = l_stringBuffer
            if (jexc != 0) {
    break
    }
            {
                var l_index int64 = 0
            _ = l_index
                var jfirst_N67942 bool = true
_ = jfirst_N67942
                for {
                    if (!jfirst_N67942) {
                        l_index = ji(l_index + 1)
                    }
                    jfirst_N67942 = false
                    if (!jt(jb(l_index < jr_alen(l_array)))) {
                        break
                    }
                jm_append_1__hS(l_stringBuffer, jm_toString_0(Byte__new_1(jr_aget(l_array, l_index))))
                if (jexc != 0) {
    break
    }
                if jt(jb(l_index < ji(jr_alen(l_array) - 1))) {
                    jm_append_1__hS(l_stringBuffer, jgetf_SPACE(CommonSeps__s_getInstance_0()))
                    if (jexc != 0) {
    break
    }
                }
                }
            }
            if (jexc != 0) {
    break
    }
            return jm_toString_0(l_stringBuffer)
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            var l_commonStrings int64 = CommonStrings__s_getInstance_0()
            _ = l_commonStrings
            if (jexc != 0) {
    return 0
    }
            PreLogUtil__s_putOE_4__hSSSU(jgetf_EXCEPTION(l_commonStrings), jr_literal(&jls_d807a72de49c, "DatabaseEncoder"), jr_literal(&jls_40a380471574, "decode"), l_e)
            if (jexc != 0) {
    return 0
    }
            return jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func DatabaseEncoder__s_decode_1__pS(p_value int64) int64 {
    DatabaseEncoder__clinit()
    var l_value int64 = p_value
    _ = l_value
        for {
            var l_tokenizer int64 = Tokenizer__new_1(jgetf_SPACE(CommonSeps__s_getInstance_0()))
            _ = l_tokenizer
            if (jexc != 0) {
    break
    }
            var l_vector int64 = jm_getTokensFromString_2__hSO__xString_BasicArrayListD(l_tokenizer, l_value, BasicArrayListD__new_0())
            _ = l_vector
            if (jexc != 0) {
    break
    }
            var l_size int64 = jm_size_0(l_vector)
            _ = l_size
            if (jexc != 0) {
    break
    }
            var l_decode int64 = jr_newArray(l_size)
            _ = l_decode
            if (jexc != 0) {
    break
    }
            var l_byteOfData int64 = 0
            _ = l_byteOfData
            {
                var l_index int64 = 0
            _ = l_index
                var jfirst_N68725 bool = true
_ = jfirst_N68725
                for {
                    if (!jfirst_N68725) {
                        l_index = ji(l_index + 1)
                    }
                    jfirst_N68725 = false
                    if (!jt(jb(l_index < l_size))) {
                        break
                    }
                l_byteOfData = jr_aget(jgetf_objectArray(l_vector), l_index)
                if (jexc != 0) {
    break
    }
                jr_aset(l_decode, l_index, Byte__s_parseByte_1__hS(l_byteOfData))
                if (jexc != 0) {
    break
    }
                }
            }
            if (jexc != 0) {
    break
    }
            return l_decode
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            var l_commonStrings int64 = CommonStrings__s_getInstance_0()
            _ = l_commonStrings
            if (jexc != 0) {
    return 0
    }
            PreLogUtil__s_putSE_4__hSSSU(jgetf_EXCEPTION(l_commonStrings), jr_literal(&jls_d807a72de49c, "DatabaseEncoder"), jr_literal(&jls_40a380471574, "decode"), l_e)
            if (jexc != 0) {
    return 0
    }
            return jgetf_NULL_BYTE_ARRAY(NullUtil__s_getInstance_0())
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_d807a72de49c int64 = 0
var jls_40a380471574 int64 = 0

