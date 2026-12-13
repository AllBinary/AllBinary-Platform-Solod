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

// jclass LurchRotationAI extends LurchAI
// jfield LurchRotationAI rotationAnimationInterface
var LurchRotationAI__sinit int64 = 0
func LurchRotationAI__clinit() int64 {
    if (LurchRotationAI__sinit != 0) {
        return 0
    }
    LurchRotationAI__sinit = 1
    LurchAI__clinit()
    return 0
    return 0
}
func LurchRotationAI__initFields(this int64) int64 {
    return 0
    return 0
}
func LurchRotationAI__init_2(this int64, p_ownerLayerInterface int64, p_gameInput int64) int64 {
    var l_ownerLayerInterface int64 = p_ownerLayerInterface
    _ = l_ownerLayerInterface
    var l_gameInput int64 = p_gameInput
    _ = l_gameInput
        LurchAI__init_2(this, l_ownerLayerInterface, l_gameInput)
        if (jexc != 0) {
    return 0
    }
        LurchRotationAI__initFields(this)
        var l_rotationAnimationInterfaceCompositeInterface int64 = jm_getOwnerLayerInterface_0(this)
        _ = l_rotationAnimationInterfaceCompositeInterface
        if (jexc != 0) {
    return 0
    }
        LurchRotationAI__uset_rotationAnimationInterface(this, jm_getRotationAnimationInterface_0(l_rotationAnimationInterfaceCompositeInterface))
        if (jexc != 0) {
    return 0
    }
        jm_update_0(this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func LurchRotationAI__new_2(p_ownerLayerInterface int64, p_gameInput int64) int64 {
    LurchRotationAI__clinit()
    var this int64 = jnew(jcid_LurchRotationAI, jsize_LurchRotationAI)
    _ = this
    LurchRotationAI__init_2(this, p_ownerLayerInterface, p_gameInput)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func LurchRotationAI__m_reverse_0(this int64) int64 {
        LurchAI__m_reverse_0(this)
        if (jexc != 0) {
    return 0
    }
        jm_update_0(this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func LurchRotationAI__m_update_0(this int64) int64 {
        if jt(jb(LurchRotationAI__uget_currentRelativeAngle(this) == 0)) {
            var l_rotationAnimationInterface int64 = LurchRotationAI__uget_rotationAnimationInterface(this)
            _ = l_rotationAnimationInterface
            var l_angleIncrementInfo int64 = jm_getAngleIncrementInfo_0(jm_getAngleInfoP_0(l_rotationAnimationInterface))
            _ = l_angleIncrementInfo
            if (jexc != 0) {
    return 0
    }
            var l_rotationAnimationInterfaceCompositeInterface int64 = jm_getOwnerLayerInterface_0(this)
            _ = l_rotationAnimationInterfaceCompositeInterface
            if (jexc != 0) {
    return 0
    }
            jm_setFrame_1__hI(l_rotationAnimationInterfaceCompositeInterface, jm_intValue_0(jgetf_RIGHT_FRAME(l_angleIncrementInfo)))
            if (jexc != 0) {
    return 0
    }
        } else if jt(jb(LurchRotationAI__uget_currentRelativeAngle(this) == 180)) {
            var l_rotationAnimationInterface int64 = LurchRotationAI__uget_rotationAnimationInterface(this)
            _ = l_rotationAnimationInterface
            var l_angleIncrementInfo int64 = jm_getAngleIncrementInfo_0(jm_getAngleInfoP_0(l_rotationAnimationInterface))
            _ = l_angleIncrementInfo
            if (jexc != 0) {
    return 0
    }
            var l_rotationAnimationInterfaceCompositeInterface int64 = jm_getOwnerLayerInterface_0(this)
            _ = l_rotationAnimationInterfaceCompositeInterface
            if (jexc != 0) {
    return 0
    }
            jm_setFrame_1__hI(l_rotationAnimationInterfaceCompositeInterface, jm_intValue_0(jgetf_LEFT_FRAME(l_angleIncrementInfo)))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}

