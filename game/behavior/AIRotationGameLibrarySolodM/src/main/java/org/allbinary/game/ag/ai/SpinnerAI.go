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

// jclass SpinnerAI extends BasicAI
// jfield SpinnerAI isEven direction
var SpinnerAI__sinit int64 = 0
func SpinnerAI__clinit() int64 {
    if (SpinnerAI__sinit != 0) {
        return 0
    }
    SpinnerAI__sinit = 1
    BasicAI__clinit()
    return 0
    return 0
}
func SpinnerAI__initFields(this int64) int64 {
    return 0
    return 0
}
func SpinnerAI__init_3(this int64, p_direction int64, p_ownerLayerInterface int64, p_gameInput int64) int64 {
    var l_direction int64 = p_direction
    _ = l_direction
    var l_ownerLayerInterface int64 = p_ownerLayerInterface
    _ = l_ownerLayerInterface
    var l_gameInput int64 = p_gameInput
    _ = l_gameInput
        BasicAI__init_2(this, l_ownerLayerInterface, l_gameInput)
        if (jexc != 0) {
    return 0
    }
        SpinnerAI__initFields(this)
        SpinnerAI__uset_direction(this, l_direction)
    return 0
    return 0
}
func SpinnerAI__new_3(p_direction int64, p_ownerLayerInterface int64, p_gameInput int64) int64 {
    SpinnerAI__clinit()
    var this int64 = jnew(jcid_SpinnerAI, jsize_SpinnerAI)
    _ = this
    SpinnerAI__init_3(this, p_direction, p_ownerLayerInterface, p_gameInput)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func SpinnerAI__m_processAI_1__pO(this int64, p_allBinaryLayerManager int64) int64 {
    var l_allBinaryLayerManager int64 = p_allBinaryLayerManager
    _ = l_allBinaryLayerManager
        if jt(SpinnerAI__uget_isEven(this)) {
            BasicAI__m_processKeyAI_1__hI(this, jr_aget(SpinnerAI__uget_direction(this), 0))
            if (jexc != 0) {
    return 0
    }
            SpinnerAI__uset_isEven(this, 0)
        } else {
            BasicAI__m_processKeyAI_1__hI(this, Canvas__sget_KEY_NUM1())
            if (jexc != 0) {
    return 0
    }
            SpinnerAI__uset_isEven(this, 1)
        }
    return 0
    return 0
}

