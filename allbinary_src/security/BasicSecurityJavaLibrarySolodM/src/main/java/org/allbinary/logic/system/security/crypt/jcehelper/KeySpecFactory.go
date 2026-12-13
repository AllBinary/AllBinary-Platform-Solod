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

// jclass KeySpecFactory extends Object
// jfield KeySpecFactory DES DESEDE BLOWFISH
var KeySpecFactory__sinit int64 = 0
var KeySpecFactory__sv_instance int64 = 0
func KeySpecFactory__sget_instance() int64 {
    KeySpecFactory__clinit()
    return KeySpecFactory__sv_instance
    return 0
}
func KeySpecFactory__sset_instance(v int64) int64 {
    KeySpecFactory__clinit()
    KeySpecFactory__sv_instance = v
    return v
    return 0
}
func KeySpecFactory__clinit() int64 {
    if (KeySpecFactory__sinit != 0) {
        return 0
    }
    KeySpecFactory__sinit = 1
    Object__clinit()
    KeySpecFactory__sv_instance = KeySpecFactory__new_0()
    return 0
    return 0
}
func KeySpecFactory__initFields(this int64) int64 {
    KeySpecFactory__uset_DES(this, jr_literal(&jls_69d62a1e6793, "DES"))
    if (jexc != 0) {
        return 0
    }
    KeySpecFactory__uset_DESEDE(this, jr_literal(&jls_e67bd98a9469, "DESede"))
    if (jexc != 0) {
        return 0
    }
    KeySpecFactory__uset_BLOWFISH(this, jr_literal(&jls_79077e7c1709, "Blowfish"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func KeySpecFactory__s_getInstance_0() int64 {
    KeySpecFactory__clinit()
        return KeySpecFactory__sget_instance()
    return 0
    return 0
}
func KeySpecFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    KeySpecFactory__initFields(this)
    return 0
    return 0
}
func KeySpecFactory__new_0() int64 {
    KeySpecFactory__clinit()
    var this int64 = jnew(jcid_KeySpecFactory, jsize_KeySpecFactory)
    _ = this
    KeySpecFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func KeySpecFactory__m_getInstance_2__pSA(this int64, p_algorithm int64, p_keyData int64) int64 {
    var l_algorithm int64 = p_algorithm
    _ = l_algorithm
    var l_keyData int64 = p_keyData
    _ = l_keyData
        for {
            var l_tsUtil int64 = TsUtil__s_getInstance_0()
            _ = l_tsUtil
            if (jexc != 0) {
    break
    }
            if jt(jb(jm_compareTo_2__hSS(l_tsUtil, l_algorithm, KeySpecFactory__uget_DES(this)) == 0)) {
                return DESKeySpec__new_1(l_keyData)
            } else if jt(jb(jm_compareTo_2__hSS(l_tsUtil, l_algorithm, KeySpecFactory__uget_DESEDE(this)) == 0)) {
                return DESedeKeySpec__new_1(l_keyData)
            } else {
                jthrow(RuntimeException__new_0())
                if (jexc != 0) {
    break
    }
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
            PreLogUtil__s_putOE_4__hSOSU(jgetf_EXCEPTION(l_commonStrings), this, jgetf_GET_INSTANCE(l_commonStrings), l_e)
            if (jexc != 0) {
    return 0
    }
            jthrow(RuntimeException__new_0())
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
var jls_69d62a1e6793 int64 = 0
var jls_e67bd98a9469 int64 = 0
var jls_79077e7c1709 int64 = 0

