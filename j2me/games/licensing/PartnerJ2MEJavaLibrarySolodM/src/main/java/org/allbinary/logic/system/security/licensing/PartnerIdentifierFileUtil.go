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
// jpackage org.allbinary.logic.system.security.licensing

// jclass PartnerIdentifierFileUtil extends Object
// jfield PartnerIdentifierFileUtil logUtil FILE_NAME
var PartnerIdentifierFileUtil__sinit int64 = 0
var PartnerIdentifierFileUtil__sv_instance int64 = 0
func PartnerIdentifierFileUtil__sget_instance() int64 {
    PartnerIdentifierFileUtil__clinit()
    return PartnerIdentifierFileUtil__sv_instance
    return 0
}
func PartnerIdentifierFileUtil__sset_instance(v int64) int64 {
    PartnerIdentifierFileUtil__clinit()
    PartnerIdentifierFileUtil__sv_instance = v
    return v
    return 0
}
func PartnerIdentifierFileUtil__clinit() int64 {
    if (PartnerIdentifierFileUtil__sinit != 0) {
        return 0
    }
    PartnerIdentifierFileUtil__sinit = 1
    Object__clinit()
    PartnerIdentifierFileUtil__sv_instance = PartnerIdentifierFileUtil__new_0()
    return 0
    return 0
}
func PartnerIdentifierFileUtil__initFields(this int64) int64 {
    PartnerIdentifierFileUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    PartnerIdentifierFileUtil__uset_FILE_NAME(this, jr_literal(&jls_72d45c775e2b, "partner.txt"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func PartnerIdentifierFileUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return PartnerIdentifierFileUtil__initFields(this)
    return 0
}
func PartnerIdentifierFileUtil__new_0() int64 {
    PartnerIdentifierFileUtil__clinit()
    var this int64 = jnew(jcid_PartnerIdentifierFileUtil, jsize_PartnerIdentifierFileUtil)
    _ = this
    PartnerIdentifierFileUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PartnerIdentifierFileUtil__s_getInstance_0() int64 {
    PartnerIdentifierFileUtil__clinit()
        return PartnerIdentifierFileUtil__sget_instance()
    return 0
    return 0
}
func PartnerIdentifierFileUtil__m_get_0(this int64) int64 {
        for {
            var l_resourceUtil int64 = ResourceUtil__s_getInstance_0()
            _ = l_resourceUtil
            if (jexc != 0) {
    break
    }
            var l_inputStream int64 = jm_getResourceAsStream_1__hS(l_resourceUtil, PartnerIdentifierFileUtil__uget_FILE_NAME(this))
            _ = l_inputStream
            if (jexc != 0) {
    break
    }
            var l_inputStreamReader int64 = InputStreamReader__new_1(l_inputStream)
            _ = l_inputStreamReader
            if (jexc != 0) {
    break
    }
            var l_chars int64 = jr_newArray(30)
            _ = l_chars
            if (jexc != 0) {
    break
    }
            var l_size int64 = jm_read_1__hA(l_inputStreamReader, l_chars)
            _ = l_size
            if (jexc != 0) {
    break
    }
            var l_partnerString int64 = jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
            _ = l_partnerString
            if (jexc != 0) {
    break
    }
            if jt(jb(l_size > 0)) {
                l_partnerString = jr_newString3(l_chars, 0, l_size)
                if (jexc != 0) {
    break
    }
            }
            jm_close_0(l_inputStreamReader)
            if (jexc != 0) {
    break
    }
            return l_partnerString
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
            jm_put_4__hSOSU(PartnerIdentifierFileUtil__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_GET(l_commonStrings), l_e)
            if (jexc != 0) {
    return 0
    }
            return jgetf_NULL_STRING(StringUtil__s_getInstance_0())
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_72d45c775e2b int64 = 0

