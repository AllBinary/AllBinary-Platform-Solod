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
// jpackage org.allbinary.logic.system.security.crypt.jcehelper

// jclass BasicCrypt extends Object implements CryptInterface
// jfield BasicCrypt byteUtil key
var BasicCrypt__sinit int64 = 0
func BasicCrypt__clinit() int64 {
    if (BasicCrypt__sinit != 0) {
        return 0
    }
    BasicCrypt__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func BasicCrypt__initFields(this int64) int64 {
    BasicCrypt__uset_byteUtil(this, ByteUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BasicCrypt__init_1(this int64, p_keyAsString int64) int64 {
    var l_keyAsString int64 = p_keyAsString
    _ = l_keyAsString
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    BasicCrypt__initFields(this)
        var l_key int64 = jgetf_NULL_BYTE_ARRAY(NullUtil__s_getInstance_0())
        _ = l_key
        if (jexc != 0) {
    return 0
    }
        for {
            l_key = jm_getByteArray_1__hS(TsUtil__s_getInstance_0(), l_keyAsString)
            if (jexc != 0) {
    break
    }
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
            PreLogUtil__s_putOE_4__hSOSU(jgetf_EXCEPTION(l_commonStrings), this, jr_literal(&jls_70e5c37615ba, "AbCrypt(alg,key)"), l_e)
            if (jexc != 0) {
    return 0
    }
        }
        if (jexc != 0) {
    return 0
    }
        BasicCrypt__uset_key(this, l_key)
    return 0
    return 0
}
func BasicCrypt__new_1(p_keyAsString int64) int64 {
    BasicCrypt__clinit()
    var this int64 = jnew(jcid_BasicCrypt, jsize_BasicCrypt)
    _ = this
    BasicCrypt__init_1(this, p_keyAsString)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicCrypt__m_encrypt_1__pA(this int64, p_array int64) int64 {
    var l_array int64 = p_array
    _ = l_array
        for {
            return jm_mutilate_1__hA(this, l_array)
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            PreLogUtil__s_putOE_4__hSOSU(jr_literal(&jls_23522222db1b, "Encrypt Failed"), this, jr_literal(&jls_7e21a073c084, "encrypt"), l_e)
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
func BasicCrypt__m_decrypt_1__pA(this int64, p_array int64) int64 {
    var l_array int64 = p_array
    _ = l_array
        for {
            return jm_mutilate_1__hA(this, l_array)
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            PreLogUtil__s_putOE_4__hSOSU(jr_literal(&jls_3f213decbbc0, "decrypt Failed"), this, jr_literal(&jls_1f753c1abf7d, "decrypt"), l_e)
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
func BasicCrypt__m_mutilate_1__pA(this int64, p_array int64) int64 {
    var l_array int64 = p_array
    _ = l_array
        var l_value int64 = 0
        _ = l_value
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N67760 bool = true
_ = jfirst_N67760
            for {
                if (!jfirst_N67760) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N67760 = false
                if (!jt(jb(l_index < jr_alen(BasicCrypt__uget_key(this))))) {
                    break
                }
            l_value = jr_aget(BasicCrypt__uget_key(this), l_index)
            if (jexc != 0) {
    break
    }
            l_array = jm_xor_2__hAI(BasicCrypt__uget_byteUtil(this), l_array, l_value)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return l_array
    return 0
    return 0
}
var jls_70e5c37615ba int64 = 0
var jls_23522222db1b int64 = 0
var jls_7e21a073c084 int64 = 0
var jls_3f213decbbc0 int64 = 0
var jls_1f753c1abf7d int64 = 0

