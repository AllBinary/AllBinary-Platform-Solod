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

// jclass RightTouchInputToGameKeyEventAction extends GameKeyCompleteMotionGestureInputEvent
var RightTouchInputToGameKeyEventAction__sinit int64 = 0
var RightTouchInputToGameKeyEventAction__sv_instance int64 = 0
func RightTouchInputToGameKeyEventAction__sget_instance() int64 {
    RightTouchInputToGameKeyEventAction__clinit()
    return RightTouchInputToGameKeyEventAction__sv_instance
    return 0
}
func RightTouchInputToGameKeyEventAction__sset_instance(v int64) int64 {
    RightTouchInputToGameKeyEventAction__clinit()
    RightTouchInputToGameKeyEventAction__sv_instance = v
    return v
    return 0
}
func RightTouchInputToGameKeyEventAction__clinit() int64 {
    if (RightTouchInputToGameKeyEventAction__sinit != 0) {
        return 0
    }
    RightTouchInputToGameKeyEventAction__sinit = 1
    GameKeyCompleteMotionGestureInputEvent__clinit()
    RightTouchInputToGameKeyEventAction__sv_instance = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
    return 0
    return 0
}
func RightTouchInputToGameKeyEventAction__initFields(this int64) int64 {
    return 0
    return 0
}
func RightTouchInputToGameKeyEventAction__s_getInstance_0() int64 {
    RightTouchInputToGameKeyEventAction__clinit()
        if jt(jb(RightTouchInputToGameKeyEventAction__sget_instance() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))) {
            RightTouchInputToGameKeyEventAction__sset_instance(RightTouchInputToGameKeyEventAction__new_0())
            if (jexc != 0) {
    return 0
    }
        }
        return RightTouchInputToGameKeyEventAction__sget_instance()
    return 0
    return 0
}
func RightTouchInputToGameKeyEventAction__init_0(this int64) int64 {
        GameKeyCompleteMotionGestureInputEvent__init_3(this, jr_literal(&jls_14976e6ee943, "Right Action"), jgetf_RIGHT(TouchMotionGestureFactory__s_getInstance_0()), jm_getInputMapping_0(jm_getPersistentInputMappingInstance_0(PlatformInputMappingFactory__s_getInstance_0())))
        if (jexc != 0) {
    return 0
    }
        RightTouchInputToGameKeyEventAction__initFields(this)
    return 0
    return 0
}
func RightTouchInputToGameKeyEventAction__new_0() int64 {
    RightTouchInputToGameKeyEventAction__clinit()
    var this int64 = jnew(jcid_RightTouchInputToGameKeyEventAction, jsize_RightTouchInputToGameKeyEventAction)
    _ = this
    RightTouchInputToGameKeyEventAction__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_14976e6ee943 int64 = 0

