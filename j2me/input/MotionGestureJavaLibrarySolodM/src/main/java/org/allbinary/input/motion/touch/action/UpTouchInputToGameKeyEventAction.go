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

// jclass UpTouchInputToGameKeyEventAction extends GameKeyCompleteMotionGestureInputEvent
var UpTouchInputToGameKeyEventAction__sinit int64 = 0
var UpTouchInputToGameKeyEventAction__sv_instance int64 = 0
func UpTouchInputToGameKeyEventAction__sget_instance() int64 {
    UpTouchInputToGameKeyEventAction__clinit()
    return UpTouchInputToGameKeyEventAction__sv_instance
    return 0
}
func UpTouchInputToGameKeyEventAction__sset_instance(v int64) int64 {
    UpTouchInputToGameKeyEventAction__clinit()
    UpTouchInputToGameKeyEventAction__sv_instance = v
    return v
    return 0
}
func UpTouchInputToGameKeyEventAction__clinit() int64 {
    if (UpTouchInputToGameKeyEventAction__sinit != 0) {
        return 0
    }
    UpTouchInputToGameKeyEventAction__sinit = 1
    GameKeyCompleteMotionGestureInputEvent__clinit()
    UpTouchInputToGameKeyEventAction__sv_instance = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
    return 0
    return 0
}
func UpTouchInputToGameKeyEventAction__initFields(this int64) int64 {
    return 0
    return 0
}
func UpTouchInputToGameKeyEventAction__s_getInstance_0() int64 {
    UpTouchInputToGameKeyEventAction__clinit()
        if jt(jb(UpTouchInputToGameKeyEventAction__sget_instance() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))) {
            UpTouchInputToGameKeyEventAction__sset_instance(UpTouchInputToGameKeyEventAction__new_0())
            if (jexc != 0) {
    return 0
    }
        }
        return UpTouchInputToGameKeyEventAction__sget_instance()
    return 0
    return 0
}
func UpTouchInputToGameKeyEventAction__init_0(this int64) int64 {
        GameKeyCompleteMotionGestureInputEvent__init_3(this, jr_literal(&jls_1c6518ed36a7, "Up Action"), jgetf_UP(TouchMotionGestureFactory__s_getInstance_0()), jm_getInputMapping_0(jm_getPersistentInputMappingInstance_0(PlatformInputMappingFactory__s_getInstance_0())))
        if (jexc != 0) {
    return 0
    }
        UpTouchInputToGameKeyEventAction__initFields(this)
    return 0
    return 0
}
func UpTouchInputToGameKeyEventAction__new_0() int64 {
    UpTouchInputToGameKeyEventAction__clinit()
    var this int64 = jnew(jcid_UpTouchInputToGameKeyEventAction, jsize_UpTouchInputToGameKeyEventAction)
    _ = this
    UpTouchInputToGameKeyEventAction__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_1c6518ed36a7 int64 = 0

