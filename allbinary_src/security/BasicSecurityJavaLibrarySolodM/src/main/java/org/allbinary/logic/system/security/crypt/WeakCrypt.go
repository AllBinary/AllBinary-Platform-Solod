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

// jclass WeakCrypt extends Object
// jfield WeakCrypt tsUtil abCrypt
var WeakCrypt__sinit int64 = 0
var WeakCrypt__sv_keys int64 = 0
func WeakCrypt__sget_keys() int64 {
    WeakCrypt__clinit()
    return WeakCrypt__sv_keys
    return 0
}
func WeakCrypt__sset_keys(v int64) int64 {
    WeakCrypt__clinit()
    WeakCrypt__sv_keys = v
    return v
    return 0
}
var WeakCrypt__sv_KEYMAX int64 = 0
func WeakCrypt__sget_KEYMAX() int64 {
    WeakCrypt__clinit()
    return WeakCrypt__sv_KEYMAX
    return 0
}
func WeakCrypt__sset_KEYMAX(v int64) int64 {
    WeakCrypt__clinit()
    WeakCrypt__sv_KEYMAX = v
    return v
    return 0
}
func WeakCrypt__clinit() int64 {
    if (WeakCrypt__sinit != 0) {
        return 0
    }
    WeakCrypt__sinit = 1
    Object__clinit()
    WeakCrypt__sv_keys = jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_newArray(23), 0, jr_literal(&jls_dfba9b5b6b08, "qwres6qewrupoi1132790jfahleavi89398")), 1, jr_literal(&jls_9aaefc94876a, "143uk32lngf8675gt1tv9214uvt924ut9u9")), 2, jr_literal(&jls_e381ccc15b6c, "12kvjlvlkv11445v12951v512v9m51295v1")), 3, jr_literal(&jls_a8b730ebe4a0, "gampipoiupg4g43y5u238tu2485u20u0932")), 4, jr_literal(&jls_e9be2661b0f8, "a93u5uu02s2d2g3259u4395u409u093u9vu")), 5, jr_literal(&jls_266946df4701, "nlkxzj90je3mln9l8l89qjf0j3v50j23r9j")), 6, jr_literal(&jls_3014888b280e, "2lk5fn5j23nr8f0233vq35n23jn58vhy843")), 7, jr_literal(&jls_507ae75e6726, "9q24334m598t092tkn2iv0982456n425j9g")), 8, jr_literal(&jls_0dc8fde43091, "5m9uvmt9436243m5v34g09d43i52ki35g99")), 9, jr_literal(&jls_56d755d09a32, "n123lr1iubiu2br32lv32rbu23b32ub2rlb")), 10, jr_literal(&jls_98ce15fb9b07, "va0u0iovji2ojpvj2oij22poiu4ov2uv28v")), 11, jr_literal(&jls_536971dc75f3, "bkk80gn2v9uc902340ut209pcup0u09utc9")), 12, jr_literal(&jls_b587c2981bc8, "mn32m32neee23c42fn32nf3mf2n3fn2m3fm")), 13, jr_literal(&jls_7b620d2f85a6, "zcxpozo3423voizupovsijevnv3n33o33n3")), 14, jr_literal(&jls_e42f8f283f44, "v0345324thv93h03893893vh893v8h3vhzz")), 15, jr_literal(&jls_d082c4b19ea3, "v8na898v8wyef9ty39yv98yaw39yeeyf8ye")), 16, jr_literal(&jls_d2ff7898edc8, "45zd36d34jg09434hfshp8uj9sy8s7cyr78")), 17, jr_literal(&jls_e7296a4efba2, "b098yy0908vdvh983b2lb327980a76s5e5e")), 18, jr_literal(&jls_5a62466debdb, "v90y9v9p8y3r98pagsdgsagyr6y3985yhfh")), 19, jr_literal(&jls_4f0066d0e917, "vblkzhhzp8yvzi8u4t9856456zy3rv8a388")), 20, jr_literal(&jls_b1ad2e4d6202, "da7696023rgf28dssfa98asd879hg32hewe")), 21, jr_literal(&jls_72fdb036d20a, "afo7d6ffkjb3jr3i34gb24ytuvu3jr3uryf")), 22, jr_literal(&jls_d9bddd2ec5d9, "4gijvqo8vq984hv984hj5j3511h832hf833"))
    WeakCrypt__sv_KEYMAX = jr_alen(WeakCrypt__sget_keys())
    return 0
    return 0
}
func WeakCrypt__initFields(this int64) int64 {
    WeakCrypt__uset_tsUtil(this, TsUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    WeakCrypt__uset_abCrypt(this, AbCrypt__new_1(jgetf_DES(KeySpecFactory__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func WeakCrypt__init_1(this int64, p_key int64) int64 {
    var l_key int64 = p_key
    _ = l_key
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    WeakCrypt__initFields(this)
        for {
            jm_init_1__hU(WeakCrypt__uget_abCrypt(this), jr_aget(WeakCrypt__sget_keys(), l_key))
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
            PreLogUtil__s_putOE_4__hSOSU(jgetf_EXCEPTION(l_commonStrings), this, jr_literal(&jls_a57a130e6af2, "SuperCrypt(key)"), l_e)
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
func WeakCrypt__new_1(p_key int64) int64 {
    WeakCrypt__clinit()
    var this int64 = jnew(jcid_WeakCrypt, jsize_WeakCrypt)
    _ = this
    WeakCrypt__init_1(this, p_key)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func WeakCrypt__m_encrypt_1__pS(this int64, p_value int64) int64 {
    var l_value int64 = p_value
    _ = l_value
        for {
            var l_crypted int64 = jm_encrypt_1__hU(WeakCrypt__uget_abCrypt(this), jm_getByteArray_1__hS(WeakCrypt__uget_tsUtil(this), l_value))
            _ = l_crypted
            if (jexc != 0) {
    break
    }
            return DatabaseEncoder__s_encode_1__hA(l_crypted)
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
            return jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func WeakCrypt__m_decrypt_1__pS(this int64, p_value int64) int64 {
    var l_value int64 = p_value
    _ = l_value
        for {
            var l_decrypted int64 = jm_decrypt_1__hU(WeakCrypt__uget_abCrypt(this), DatabaseEncoder__s_decode_1__hS(l_value))
            _ = l_decrypted
            if (jexc != 0) {
    break
    }
            return jr_newString1(l_decrypted)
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
            return jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_dfba9b5b6b08 int64 = 0
var jls_9aaefc94876a int64 = 0
var jls_e381ccc15b6c int64 = 0
var jls_a8b730ebe4a0 int64 = 0
var jls_e9be2661b0f8 int64 = 0
var jls_266946df4701 int64 = 0
var jls_3014888b280e int64 = 0
var jls_507ae75e6726 int64 = 0
var jls_0dc8fde43091 int64 = 0
var jls_56d755d09a32 int64 = 0
var jls_98ce15fb9b07 int64 = 0
var jls_536971dc75f3 int64 = 0
var jls_b587c2981bc8 int64 = 0
var jls_7b620d2f85a6 int64 = 0
var jls_e42f8f283f44 int64 = 0
var jls_d082c4b19ea3 int64 = 0
var jls_d2ff7898edc8 int64 = 0
var jls_e7296a4efba2 int64 = 0
var jls_5a62466debdb int64 = 0
var jls_4f0066d0e917 int64 = 0
var jls_b1ad2e4d6202 int64 = 0
var jls_72fdb036d20a int64 = 0
var jls_d9bddd2ec5d9 int64 = 0
var jls_a57a130e6af2 int64 = 0
var jls_23522222db1b int64 = 0
var jls_7e21a073c084 int64 = 0
var jls_3f213decbbc0 int64 = 0
var jls_1f753c1abf7d int64 = 0

