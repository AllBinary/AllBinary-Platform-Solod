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

// jclass InApplicationPurchaseFactory extends Object
var InApplicationPurchaseFactory__sinit int64 = 0
var InApplicationPurchaseFactory__sv_instance int64 = 0
func InApplicationPurchaseFactory__sget_instance() int64 {
    InApplicationPurchaseFactory__clinit()
    return InApplicationPurchaseFactory__sv_instance
    return 0
}
func InApplicationPurchaseFactory__sset_instance(v int64) int64 {
    InApplicationPurchaseFactory__clinit()
    InApplicationPurchaseFactory__sv_instance = v
    return v
    return 0
}
func InApplicationPurchaseFactory__clinit() int64 {
    if (InApplicationPurchaseFactory__sinit != 0) {
        return 0
    }
    InApplicationPurchaseFactory__sinit = 1
    Object__clinit()
    InApplicationPurchaseFactory__sv_instance = InApplicationPurchaseFactory__new_0()
    return 0
    return 0
}
func InApplicationPurchaseFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func InApplicationPurchaseFactory__s_getInstance_0() int64 {
    InApplicationPurchaseFactory__clinit()
        return InApplicationPurchaseFactory__sget_instance()
    return 0
    return 0
}
func InApplicationPurchaseFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    InApplicationPurchaseFactory__initFields(this)
    return 0
    return 0
}
func InApplicationPurchaseFactory__new_0() int64 {
    InApplicationPurchaseFactory__clinit()
    var this int64 = jnew(jcid_InApplicationPurchaseFactory, jsize_InApplicationPurchaseFactory)
    _ = this
    InApplicationPurchaseFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func InApplicationPurchaseFactory__m_init_2__pOO(this int64, p_anyType int64, p_stateObject int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
    var l_stateObject int64 = p_stateObject
    _ = l_stateObject
    return 0
    return 0
}
func InApplicationPurchaseFactory__m_onCreate_2__pOO(this int64, p_anyType int64, p_stateObject int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
    var l_stateObject int64 = p_stateObject
    _ = l_stateObject
    return 0
    return 0
}
func InApplicationPurchaseFactory__m_onStart_0(this int64) int64 {
    return 0
    return 0
}
func InApplicationPurchaseFactory__m_onResult_3__pIIO(this int64, p_requestCode int64, p_resultCode int64, p_data int64) int64 {
    var l_requestCode int64 = p_requestCode
    _ = l_requestCode
    var l_resultCode int64 = p_resultCode
    _ = l_resultCode
    var l_data int64 = p_data
    _ = l_data
    return 0
    return 0
}
func InApplicationPurchaseFactory__m_onSaveState_1__pO(this int64, p_anyType int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
    return 0
    return 0
}
func InApplicationPurchaseFactory__m_onStop_0(this int64) int64 {
    return 0
    return 0
}
func InApplicationPurchaseFactory__m_onDestroy_0(this int64) int64 {
    return 0
    return 0
}
func InApplicationPurchaseFactory__m_purchase_1__pO(this int64, p_lockableFeature int64) int64 {
    var l_lockableFeature int64 = p_lockableFeature
    _ = l_lockableFeature
    return 0
    return 0
}
func InApplicationPurchaseFactory__m_isPurchased_1__pO(this int64, p_lockableFeature int64) int64 {
    var l_lockableFeature int64 = p_lockableFeature
    _ = l_lockableFeature
        return 0
    return 0
    return 0
}
func InApplicationPurchaseFactory__m_add_1__pO(this int64, p_lockableFeature int64) int64 {
    var l_lockableFeature int64 = p_lockableFeature
    _ = l_lockableFeature
    return 0
    return 0
}
func InApplicationPurchaseFactory__m_getUserName_0(this int64) int64 {
        return jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
    return 0
    return 0
}
func InApplicationPurchaseFactory__m_isEnabled_0(this int64) int64 {
        return 0
    return 0
    return 0
}

