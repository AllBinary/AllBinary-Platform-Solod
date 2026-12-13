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
// jpackage org.allbinary.logic.communication.log

// jclass ForcedLogUtil extends Object
var ForcedLogUtil__sinit int64 = 0
func ForcedLogUtil__clinit() int64 {
    if (ForcedLogUtil__sinit != 0) {
        return 0
    }
    ForcedLogUtil__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func ForcedLogUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func ForcedLogUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return ForcedLogUtil__initFields(this)
    return 0
}
func ForcedLogUtil__new_0() int64 {
    ForcedLogUtil__clinit()
    var this int64 = jnew(jcid_ForcedLogUtil, jsize_ForcedLogUtil)
    _ = this
    ForcedLogUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ForcedLogUtil__s_log_2__pSO(p_message int64, p_anyType int64) int64 {
    ForcedLogUtil__clinit()
    var l_message int64 = p_message
    _ = l_message
    var l_anyType int64 = p_anyType
    _ = l_anyType
        for {
            jthrow(Exception__new_1(l_message))
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            PreLogUtil__s_putOE_4__hSOSU(jgetf_EXCEPTION(CommonStrings__s_getInstance_0()), l_anyType, jr_literal(&jls_8bc6a02b08ab, "log"), l_e)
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
var jls_8bc6a02b08ab int64 = 0

