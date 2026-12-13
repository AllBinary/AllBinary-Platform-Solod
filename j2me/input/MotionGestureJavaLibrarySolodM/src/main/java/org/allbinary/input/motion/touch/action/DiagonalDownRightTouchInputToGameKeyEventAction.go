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

// jclass DiagonalDownRightTouchInputToGameKeyEventAction extends GameKeyCompleteMotionGestureInputEvent
var DiagonalDownRightTouchInputToGameKeyEventAction__sinit int64 = 0
var DiagonalDownRightTouchInputToGameKeyEventAction__sv_instance int64 = 0
func DiagonalDownRightTouchInputToGameKeyEventAction__sget_instance() int64 {
    DiagonalDownRightTouchInputToGameKeyEventAction__clinit()
    return DiagonalDownRightTouchInputToGameKeyEventAction__sv_instance
    return 0
}
func DiagonalDownRightTouchInputToGameKeyEventAction__sset_instance(v int64) int64 {
    DiagonalDownRightTouchInputToGameKeyEventAction__clinit()
    DiagonalDownRightTouchInputToGameKeyEventAction__sv_instance = v
    return v
    return 0
}
func DiagonalDownRightTouchInputToGameKeyEventAction__clinit() int64 {
    if (DiagonalDownRightTouchInputToGameKeyEventAction__sinit != 0) {
        return 0
    }
    DiagonalDownRightTouchInputToGameKeyEventAction__sinit = 1
    GameKeyCompleteMotionGestureInputEvent__clinit()
    DiagonalDownRightTouchInputToGameKeyEventAction__sv_instance = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
    return 0
    return 0
}
func DiagonalDownRightTouchInputToGameKeyEventAction__initFields(this int64) int64 {
    return 0
    return 0
}
func DiagonalDownRightTouchInputToGameKeyEventAction__s_getInstance_0() int64 {
    DiagonalDownRightTouchInputToGameKeyEventAction__clinit()
        if jt(jb(DiagonalDownRightTouchInputToGameKeyEventAction__sget_instance() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))) {
            DiagonalDownRightTouchInputToGameKeyEventAction__sset_instance(DiagonalDownRightTouchInputToGameKeyEventAction__new_0())
            if (jexc != 0) {
    return 0
    }
        }
        return DiagonalDownRightTouchInputToGameKeyEventAction__sget_instance()
    return 0
    return 0
}
func DiagonalDownRightTouchInputToGameKeyEventAction__init_0(this int64) int64 {
        GameKeyCompleteMotionGestureInputEvent__init_3(this, jr_literal(&jls_0edf558a76fd, "Diagonal Down Right Action"), jgetf_DIAGONAL_DOWN_RIGHT(TouchMotionGestureFactory__s_getInstance_0()), jm_getInputMapping_0(jm_getPersistentInputMappingInstance_0(PlatformInputMappingFactory__s_getInstance_0())))
        if (jexc != 0) {
    return 0
    }
        DiagonalDownRightTouchInputToGameKeyEventAction__initFields(this)
    return 0
    return 0
}
func DiagonalDownRightTouchInputToGameKeyEventAction__new_0() int64 {
    DiagonalDownRightTouchInputToGameKeyEventAction__clinit()
    var this int64 = jnew(jcid_DiagonalDownRightTouchInputToGameKeyEventAction, jsize_DiagonalDownRightTouchInputToGameKeyEventAction)
    _ = this
    DiagonalDownRightTouchInputToGameKeyEventAction__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_0edf558a76fd int64 = 0

