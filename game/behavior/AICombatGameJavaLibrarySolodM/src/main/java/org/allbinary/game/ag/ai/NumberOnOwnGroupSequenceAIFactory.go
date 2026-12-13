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
// jpackage org.allbinary.game.ag.ai

// jclass NumberOnOwnGroupSequenceAIFactory extends Object
// jfield NumberOnOwnGroupSequenceAIFactory logUtil
var NumberOnOwnGroupSequenceAIFactory__sinit int64 = 0
func NumberOnOwnGroupSequenceAIFactory__clinit() int64 {
    if (NumberOnOwnGroupSequenceAIFactory__sinit != 0) {
        return 0
    }
    NumberOnOwnGroupSequenceAIFactory__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func NumberOnOwnGroupSequenceAIFactory__initFields(this int64) int64 {
    NumberOnOwnGroupSequenceAIFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func NumberOnOwnGroupSequenceAIFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return NumberOnOwnGroupSequenceAIFactory__initFields(this)
    return 0
}
func NumberOnOwnGroupSequenceAIFactory__new_0() int64 {
    NumberOnOwnGroupSequenceAIFactory__clinit()
    var this int64 = jnew(jcid_NumberOnOwnGroupSequenceAIFactory, jsize_NumberOnOwnGroupSequenceAIFactory)
    _ = this
    NumberOnOwnGroupSequenceAIFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func NumberOnOwnGroupSequenceAIFactory__m_getInstance_4__pOAOO(this int64, p_hashtable int64, p_artificialIntelligenceInterface int64, p_ownerLayerInterface int64, p_gameInput int64) int64 {
    var l_hashtable int64 = p_hashtable
    _ = l_hashtable
    var l_artificialIntelligenceInterface int64 = p_artificialIntelligenceInterface
    _ = l_artificialIntelligenceInterface
    var l_ownerLayerInterface int64 = p_ownerLayerInterface
    _ = l_ownerLayerInterface
    var l_gameInput int64 = p_gameInput
    _ = l_gameInput
        var l_integerArray int64 = jgetf_NUMBER_ON_SAME_TEAM_SEQUENCE(NumberInSameGroupSequence__s_getInstance_0())
        _ = l_integerArray
        if (jexc != 0) {
    return 0
    }
        var l_list int64 = BasicArrayListD__new_0()
        _ = l_list
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N71278 bool = true
_ = jfirst_N71278
            for {
                if (!jfirst_N71278) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N71278 = false
                if (!jt(jb(l_index < jr_alen(l_integerArray)))) {
                    break
                }
            var l_integerCanBeNull int64 = jm_get_1__hO__xAny(l_hashtable, jr_aget(l_integerArray, l_index))
            _ = l_integerCanBeNull
            if (jexc != 0) {
    break
    }
            if jt(jb(l_integerCanBeNull == 0)) {
                break
            }
            jm_add_1__hO__xAny(l_list, l_integerCanBeNull)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_4143ba7e8c8b, "Total AI Properties: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_size_0(l_list))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_619e19beee43, " == Total AI: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jr_alen(l_artificialIntelligenceInterface))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_b6537d26cb40, " + 1"))
        if (jexc != 0) {
    return 0
    }
        var l_commonStrings int64 = CommonStrings__s_getInstance_0()
        _ = l_commonStrings
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(NumberOnOwnGroupSequenceAIFactory__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_GET_INSTANCE(l_commonStrings))
        if (jexc != 0) {
    return 0
    }
        if jt(jb(ji(jr_alen(l_artificialIntelligenceInterface) - 1) > jm_size_0(l_list))) {
            jthrow(Exception__new_1(jr_literal(&jls_bf3d1020c344, "Not enough AI properties.")))
            if (jexc != 0) {
    return 0
    }
        }
        if jt(jb(ji(jr_alen(l_artificialIntelligenceInterface) - 1) < jm_size_0(l_list))) {
            jthrow(Exception__new_1(jr_literal(&jls_d4eada21c121, "Too Many AI properties.")))
            if (jexc != 0) {
    return 0
    }
        }
        var l_numberOnSameTeam int64 = jr_newArray(jm_size_0(l_list))
        _ = l_numberOnSameTeam
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N72042 bool = true
_ = jfirst_N72042
            for {
                if (!jfirst_N72042) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N72042 = false
                if (!jt(jb(l_index < jr_alen(l_numberOnSameTeam)))) {
                    break
                }
            jr_aset(l_numberOnSameTeam, l_index, jr_aget(jgetf_objectArray(l_list), l_index))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return NumberOnOwnGroupSequenceAI__new_4(l_numberOnSameTeam, l_artificialIntelligenceInterface, l_ownerLayerInterface, l_gameInput)
    return 0
    return 0
}
var jls_4143ba7e8c8b int64 = 0
var jls_619e19beee43 int64 = 0
var jls_b6537d26cb40 int64 = 0
var jls_bf3d1020c344 int64 = 0
var jls_d4eada21c121 int64 = 0

