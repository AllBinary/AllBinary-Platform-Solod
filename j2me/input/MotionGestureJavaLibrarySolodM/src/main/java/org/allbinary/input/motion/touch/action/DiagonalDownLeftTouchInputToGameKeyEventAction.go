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

// jclass DiagonalDownLeftTouchInputToGameKeyEventAction extends GameKeyCompleteMotionGestureInputEvent
var DiagonalDownLeftTouchInputToGameKeyEventAction__sinit int64 = 0
var DiagonalDownLeftTouchInputToGameKeyEventAction__sv_instance int64 = 0
func DiagonalDownLeftTouchInputToGameKeyEventAction__sget_instance() int64 {
    DiagonalDownLeftTouchInputToGameKeyEventAction__clinit()
    return DiagonalDownLeftTouchInputToGameKeyEventAction__sv_instance
    return 0
}
func DiagonalDownLeftTouchInputToGameKeyEventAction__sset_instance(v int64) int64 {
    DiagonalDownLeftTouchInputToGameKeyEventAction__clinit()
    DiagonalDownLeftTouchInputToGameKeyEventAction__sv_instance = v
    return v
    return 0
}
func DiagonalDownLeftTouchInputToGameKeyEventAction__clinit() int64 {
    if (DiagonalDownLeftTouchInputToGameKeyEventAction__sinit != 0) {
        return 0
    }
    DiagonalDownLeftTouchInputToGameKeyEventAction__sinit = 1
    GameKeyCompleteMotionGestureInputEvent__clinit()
    DiagonalDownLeftTouchInputToGameKeyEventAction__sv_instance = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
    return 0
    return 0
}
func DiagonalDownLeftTouchInputToGameKeyEventAction__initFields(this int64) int64 {
    return 0
    return 0
}
func DiagonalDownLeftTouchInputToGameKeyEventAction__s_getInstance_0() int64 {
    DiagonalDownLeftTouchInputToGameKeyEventAction__clinit()
        if jt(jb(DiagonalDownLeftTouchInputToGameKeyEventAction__sget_instance() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))) {
            DiagonalDownLeftTouchInputToGameKeyEventAction__sset_instance(DiagonalDownLeftTouchInputToGameKeyEventAction__new_0())
            if (jexc != 0) {
    return 0
    }
        }
        return DiagonalDownLeftTouchInputToGameKeyEventAction__sget_instance()
    return 0
    return 0
}
func DiagonalDownLeftTouchInputToGameKeyEventAction__init_0(this int64) int64 {
        GameKeyCompleteMotionGestureInputEvent__init_3(this, jr_literal(&jls_e69868293035, "Diagonal Down Left Action"), jgetf_DIAGONAL_DOWN_LEFT(TouchMotionGestureFactory__s_getInstance_0()), jm_getInputMapping_0(jm_getPersistentInputMappingInstance_0(PlatformInputMappingFactory__s_getInstance_0())))
        if (jexc != 0) {
    return 0
    }
        DiagonalDownLeftTouchInputToGameKeyEventAction__initFields(this)
    return 0
    return 0
}
func DiagonalDownLeftTouchInputToGameKeyEventAction__new_0() int64 {
    DiagonalDownLeftTouchInputToGameKeyEventAction__clinit()
    var this int64 = jnew(jcid_DiagonalDownLeftTouchInputToGameKeyEventAction, jsize_DiagonalDownLeftTouchInputToGameKeyEventAction)
    _ = this
    DiagonalDownLeftTouchInputToGameKeyEventAction__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_e69868293035 int64 = 0

