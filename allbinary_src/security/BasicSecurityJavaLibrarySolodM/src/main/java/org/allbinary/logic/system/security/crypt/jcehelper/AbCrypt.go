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

// jclass AbCrypt extends Object implements CryptInterface
// jfield AbCrypt tsUtil secretComposite algorithm
var AbCrypt__sinit int64 = 0
func AbCrypt__clinit() int64 {
    if (AbCrypt__sinit != 0) {
        return 0
    }
    AbCrypt__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func AbCrypt__initFields(this int64) int64 {
    AbCrypt__uset_tsUtil(this, TsUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    AbCrypt__uset_secretComposite(this, BaseSecretComposite__sget_NULL_SECRET_COMPOSITE())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func AbCrypt__init_1(this int64, p_algorithm int64) int64 {
    var l_algorithm int64 = p_algorithm
    _ = l_algorithm
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    AbCrypt__initFields(this)
        AbCrypt__uset_algorithm(this, l_algorithm)
    return 0
    return 0
}
func AbCrypt__new_1(p_algorithm int64) int64 {
    AbCrypt__clinit()
    var this int64 = jnew(jcid_AbCrypt, jsize_AbCrypt)
    _ = this
    AbCrypt__init_1(this, p_algorithm)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AbCrypt__m_init_1__pS(this int64, p_keyAsString int64) int64 {
    var l_keyAsString int64 = p_keyAsString
    _ = l_keyAsString
        var l_commonStrings int64 = CommonStrings__s_getInstance_0()
        _ = l_commonStrings
        if (jexc != 0) {
    return 0
    }
        for {
            for {
                Security__s_addProvider_1__hO__xBouncyCastleProvider(BouncyCastleProvider__new_0())
                if (jexc != 0) {
    break
    }
                break
            }
            if (jexc != 0 && (jr_catch(jcid_Exception))) {
                var l_e int64 = jexc
_ = l_e
                jexc = 0
                PreLogUtil__s_putOE_4__hSOSU(jgetf_EXCEPTION(l_commonStrings), this, jgetf_INIT(l_commonStrings), l_e)
                if (jexc != 0) {
    break
    }
            }
            if (jexc != 0) {
    break
    }
            var l_key int64 = jm_getByteArray_1__hS(AbCrypt__uget_tsUtil(this), l_keyAsString)
            _ = l_key
            if (jexc != 0) {
    break
    }
            var l_keySpec int64 = jm_getInstance_2__hSA(KeySpecFactory__s_getInstance_0(), AbCrypt__uget_algorithm(this), l_key)
            _ = l_keySpec
            if (jexc != 0) {
    break
    }
            var l_keyFactory int64 = SecretKeyFactory__s_getInstance_1__hS(AbCrypt__uget_algorithm(this))
            _ = l_keyFactory
            if (jexc != 0) {
    break
    }
            var l_secretKey int64 = jm_generateSecret_1__hO__xKeySpec(l_keyFactory, l_keySpec)
            _ = l_secretKey
            if (jexc != 0) {
    break
    }
            var l_cipher int64 = Cipher__s_getInstance_1__hS(AbCrypt__uget_algorithm(this))
            _ = l_cipher
            if (jexc != 0) {
    break
    }
            AbCrypt__uset_secretComposite(this, SecretComposite__new_3(l_secretKey, l_cipher, l_key))
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            PreLogUtil__s_putOE_4__hSOSU(jr_literal(&jls_571cb1b544a9, "init Failed"), this, jgetf_INIT(l_commonStrings), l_e)
            if (jexc != 0) {
    return 0
    }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AbCrypt__m_encrypt_1__pA(this int64, p_array int64) int64 {
    var l_array int64 = p_array
    _ = l_array
        for {
            return jm_encrypt_1__hA(AbCrypt__uget_secretComposite(this), l_array)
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
func AbCrypt__m_decrypt_1__pA(this int64, p_array int64) int64 {
    var l_array int64 = p_array
    _ = l_array
        for {
            return jm_decrypt_1__hA(AbCrypt__uget_secretComposite(this), l_array)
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
var jls_571cb1b544a9 int64 = 0
var jls_23522222db1b int64 = 0
var jls_7e21a073c084 int64 = 0
var jls_3f213decbbc0 int64 = 0
var jls_1f753c1abf7d int64 = 0

