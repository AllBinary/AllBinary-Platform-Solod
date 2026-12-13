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
// jpackage org.allbinary.input.motion.touch.action

// jclass DiagonalUpLeftTouchInputToGameKeyEventAction extends GameKeyCompleteMotionGestureInputEvent
var DiagonalUpLeftTouchInputToGameKeyEventAction__sinit int64 = 0
var DiagonalUpLeftTouchInputToGameKeyEventAction__sv_instance int64 = 0
func DiagonalUpLeftTouchInputToGameKeyEventAction__sget_instance() int64 {
    DiagonalUpLeftTouchInputToGameKeyEventAction__clinit()
    return DiagonalUpLeftTouchInputToGameKeyEventAction__sv_instance
    return 0
}
func DiagonalUpLeftTouchInputToGameKeyEventAction__sset_instance(v int64) int64 {
    DiagonalUpLeftTouchInputToGameKeyEventAction__clinit()
    DiagonalUpLeftTouchInputToGameKeyEventAction__sv_instance = v
    return v
    return 0
}
func DiagonalUpLeftTouchInputToGameKeyEventAction__clinit() int64 {
    if (DiagonalUpLeftTouchInputToGameKeyEventAction__sinit != 0) {
        return 0
    }
    DiagonalUpLeftTouchInputToGameKeyEventAction__sinit = 1
    GameKeyCompleteMotionGestureInputEvent__clinit()
    DiagonalUpLeftTouchInputToGameKeyEventAction__sv_instance = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
    return 0
    return 0
}
func DiagonalUpLeftTouchInputToGameKeyEventAction__initFields(this int64) int64 {
    return 0
    return 0
}
func DiagonalUpLeftTouchInputToGameKeyEventAction__s_getInstance_0() int64 {
    DiagonalUpLeftTouchInputToGameKeyEventAction__clinit()
        if jt(jb(DiagonalUpLeftTouchInputToGameKeyEventAction__sget_instance() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))) {
            DiagonalUpLeftTouchInputToGameKeyEventAction__sset_instance(DiagonalUpLeftTouchInputToGameKeyEventAction__new_0())
            if (jexc != 0) {
    return 0
    }
        }
        return DiagonalUpLeftTouchInputToGameKeyEventAction__sget_instance()
    return 0
    return 0
}
func DiagonalUpLeftTouchInputToGameKeyEventAction__init_0(this int64) int64 {
        GameKeyCompleteMotionGestureInputEvent__init_3(this, jr_literal(&jls_cb24f266dbcf, "Diagonal Up Left Action"), jgetf_DIAGONAL_UP_LEFT(TouchMotionGestureFactory__s_getInstance_0()), jm_getInputMapping_0(jm_getPersistentInputMappingInstance_0(PlatformInputMappingFactory__s_getInstance_0())))
        if (jexc != 0) {
    return 0
    }
        DiagonalUpLeftTouchInputToGameKeyEventAction__initFields(this)
    return 0
    return 0
}
func DiagonalUpLeftTouchInputToGameKeyEventAction__new_0() int64 {
    DiagonalUpLeftTouchInputToGameKeyEventAction__clinit()
    var this int64 = jnew(jcid_DiagonalUpLeftTouchInputToGameKeyEventAction, jsize_DiagonalUpLeftTouchInputToGameKeyEventAction)
    _ = this
    DiagonalUpLeftTouchInputToGameKeyEventAction__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_cb24f266dbcf int64 = 0

