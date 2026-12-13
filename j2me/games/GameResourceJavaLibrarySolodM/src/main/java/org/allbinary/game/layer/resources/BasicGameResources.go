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
// jpackage org.allbinary.game.layer.resources

// jclass BasicGameResources extends Object
// jfield BasicGameResources logUtil RESOURCE RESOURCE_DESTROY
var BasicGameResources__sinit int64 = 0
var BasicGameResources__sv_stringBuffer int64 = 0
func BasicGameResources__sget_stringBuffer() int64 {
    BasicGameResources__clinit()
    return BasicGameResources__sv_stringBuffer
    return 0
}
func BasicGameResources__sset_stringBuffer(v int64) int64 {
    BasicGameResources__clinit()
    BasicGameResources__sv_stringBuffer = v
    return v
    return 0
}
func BasicGameResources__clinit() int64 {
    if (BasicGameResources__sinit != 0) {
        return 0
    }
    BasicGameResources__sinit = 1
    Object__clinit()
    BasicGameResources__sv_stringBuffer = StringMaker__new_0()
    return 0
    return 0
}
func BasicGameResources__initFields(this int64) int64 {
    BasicGameResources__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    BasicGameResources__uset_RESOURCE(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    BasicGameResources__uset_RESOURCE_DESTROY(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BasicGameResources__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    BasicGameResources__initFields(this)
    return 0
    return 0
}
func BasicGameResources__new_0() int64 {
    BasicGameResources__clinit()
    var this int64 = jnew(jcid_BasicGameResources, jsize_BasicGameResources)
    _ = this
    BasicGameResources__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicGameResources__m_init_2__pSA(this int64, p_ROOT int64, p_SIZE int64) int64 {
    var l_ROOT int64 = p_ROOT
    _ = l_ROOT
    var l_SIZE int64 = p_SIZE
    _ = l_SIZE
        for {
            var l_scale int64 = jm_intValue_0(jm_getValue_0(jgetf_SCALE(GameConfigurationCentral__s_getInstance_0())))
            _ = l_scale
            if (jexc != 0) {
    break
    }
            if jt(jb(jt(jb(l_scale > 1)) && jt(jb(ji(l_scale - 1) < jr_alen(l_SIZE))))) {
                jm_append_2__hSS(this, l_ROOT, jr_aget(l_SIZE, ji(l_scale - 1)))
                if (jexc != 0) {
    break
    }
            } else {
                jthrow(Exception__new_1(jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_4086040b142c, "Invalid Value: ")), l_scale))))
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
            jm_put_4__hSOSU(BasicGameResources__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_INIT(l_commonStrings), l_e)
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
func BasicGameResources__m_append_2__pSS(this int64, p_ROOT int64, p_sizeString int64) int64 {
    var l_ROOT int64 = p_ROOT
    _ = l_ROOT
    var l_sizeString int64 = p_sizeString
    _ = l_sizeString
        var l_DESTROY int64 = jr_literal(&jls_1620606a01fb, "_destroy")
        _ = l_DESTROY
        var l_string int64 = jm_getString_0(this)
        _ = l_string
        if (jexc != 0) {
    return 0
    }
        jm_delete_2__hII(BasicGameResources__sget_stringBuffer(), 0, jm_length_0(BasicGameResources__sget_stringBuffer()))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(BasicGameResources__sget_stringBuffer(), l_ROOT)
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(BasicGameResources__sget_stringBuffer(), l_string)
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(BasicGameResources__sget_stringBuffer(), l_sizeString)
        if (jexc != 0) {
    return 0
    }
        BasicGameResources__uset_RESOURCE(this, jm_toString_0(BasicGameResources__sget_stringBuffer()))
        if (jexc != 0) {
    return 0
    }
        jm_delete_2__hII(BasicGameResources__sget_stringBuffer(), 0, jm_length_0(BasicGameResources__sget_stringBuffer()))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(BasicGameResources__sget_stringBuffer(), l_ROOT)
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(BasicGameResources__sget_stringBuffer(), l_DESTROY)
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(BasicGameResources__sget_stringBuffer(), l_string)
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(BasicGameResources__sget_stringBuffer(), l_sizeString)
        if (jexc != 0) {
    return 0
    }
        BasicGameResources__uset_RESOURCE_DESTROY(this, jm_toString_0(BasicGameResources__sget_stringBuffer()))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicGameResources__m_getString_0(this int64) int64 {
        return jm_getName_0(GameGraphicsResourceUtil__s_getInstance_0())
    return 0
    return 0
}
var jls_4086040b142c int64 = 0
var jls_1620606a01fb int64 = 0

