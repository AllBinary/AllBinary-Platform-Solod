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
// jpackage org.allbinary.init.crypt.jcehelper

// jclass BasicCryptUtil extends Object
// jfield BasicCryptUtil logUtil tsUtil XML_START
var BasicCryptUtil__sinit int64 = 0
var BasicCryptUtil__sv_instance int64 = 0
func BasicCryptUtil__sget_instance() int64 {
    BasicCryptUtil__clinit()
    return BasicCryptUtil__sv_instance
    return 0
}
func BasicCryptUtil__sset_instance(v int64) int64 {
    BasicCryptUtil__clinit()
    BasicCryptUtil__sv_instance = v
    return v
    return 0
}
func BasicCryptUtil__clinit() int64 {
    if (BasicCryptUtil__sinit != 0) {
        return 0
    }
    BasicCryptUtil__sinit = 1
    Object__clinit()
    BasicCryptUtil__sv_instance = BasicCryptUtil__new_0()
    return 0
    return 0
}
func BasicCryptUtil__initFields(this int64) int64 {
    BasicCryptUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    BasicCryptUtil__uset_tsUtil(this, TsUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    BasicCryptUtil__uset_XML_START(this, jr_literal(&jls_c04634e2d181, "<?xml"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BasicCryptUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return BasicCryptUtil__initFields(this)
    return 0
}
func BasicCryptUtil__new_0() int64 {
    BasicCryptUtil__clinit()
    var this int64 = jnew(jcid_BasicCryptUtil, jsize_BasicCryptUtil)
    _ = this
    BasicCryptUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicCryptUtil__s_getInstance_0() int64 {
    BasicCryptUtil__clinit()
        return BasicCryptUtil__sget_instance()
    return 0
    return 0
}
func BasicCryptUtil__m_getDecryptedInputStream_2__pOO(this int64, p_inputStream int64, p_cryptInterface int64) int64 {
    var l_inputStream int64 = p_inputStream
    _ = l_inputStream
    var l_cryptInterface int64 = p_cryptInterface
    _ = l_cryptInterface
        var l_buffer int64 = ByteArrayOutputStream__new_0()
        _ = l_buffer
        if (jexc != 0) {
    return 0
    }
        var l_ch int64 = 0
        _ = l_ch
        for jt(1) {
            l_ch = jm_read_0(l_inputStream)
            if (jexc != 0) {
    break
    }
            if jt(jb(l_ch == (-1))) {
                break
            }
            jm_write_1__hI(l_buffer, l_ch)
            if (jexc != 0) {
    break
    }
        }
        if (jexc != 0) {
    return 0
    }
        var l_decrypted int64 = jm_decrypt_1__hU(l_cryptInterface, jm_toByteArray_0(l_buffer))
        _ = l_decrypted
        if (jexc != 0) {
    return 0
    }
        var l_decryptedString int64 = jr_newString1(l_decrypted)
        _ = l_decryptedString
        if (jexc != 0) {
    return 0
    }
        var l_index int64 = jm_indexOf_1__hS(l_decryptedString, BasicCryptUtil__uget_XML_START(this))
        _ = l_index
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_index > 0)) {
            l_decryptedString = jm_substring_1__hI(l_decryptedString, l_index)
            if (jexc != 0) {
    return 0
    }
        }
        return ByteArrayInputStream__new_1(jm_getByteArray_1__hS(BasicCryptUtil__uget_tsUtil(this), l_decryptedString))
    return 0
    return 0
}
var jls_c04634e2d181 int64 = 0

