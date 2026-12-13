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

// jclass DownTouchInputToGameKeyEventAction extends GameKeyCompleteMotionGestureInputEvent
var DownTouchInputToGameKeyEventAction__sinit int64 = 0
var DownTouchInputToGameKeyEventAction__sv_instance int64 = 0
func DownTouchInputToGameKeyEventAction__sget_instance() int64 {
    DownTouchInputToGameKeyEventAction__clinit()
    return DownTouchInputToGameKeyEventAction__sv_instance
    return 0
}
func DownTouchInputToGameKeyEventAction__sset_instance(v int64) int64 {
    DownTouchInputToGameKeyEventAction__clinit()
    DownTouchInputToGameKeyEventAction__sv_instance = v
    return v
    return 0
}
func DownTouchInputToGameKeyEventAction__clinit() int64 {
    if (DownTouchInputToGameKeyEventAction__sinit != 0) {
        return 0
    }
    DownTouchInputToGameKeyEventAction__sinit = 1
    GameKeyCompleteMotionGestureInputEvent__clinit()
    DownTouchInputToGameKeyEventAction__sv_instance = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
    return 0
    return 0
}
func DownTouchInputToGameKeyEventAction__initFields(this int64) int64 {
    return 0
    return 0
}
func DownTouchInputToGameKeyEventAction__s_getInstance_0() int64 {
    DownTouchInputToGameKeyEventAction__clinit()
        if jt(jb(DownTouchInputToGameKeyEventAction__sget_instance() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))) {
            DownTouchInputToGameKeyEventAction__sset_instance(DownTouchInputToGameKeyEventAction__new_0())
            if (jexc != 0) {
    return 0
    }
        }
        return DownTouchInputToGameKeyEventAction__sget_instance()
    return 0
    return 0
}
func DownTouchInputToGameKeyEventAction__init_0(this int64) int64 {
        GameKeyCompleteMotionGestureInputEvent__init_3(this, jr_literal(&jls_e3c822c0b7cc, "Down Action"), jgetf_DOWN(TouchMotionGestureFactory__s_getInstance_0()), jm_getInputMapping_0(jm_getPersistentInputMappingInstance_0(PlatformInputMappingFactory__s_getInstance_0())))
        if (jexc != 0) {
    return 0
    }
        DownTouchInputToGameKeyEventAction__initFields(this)
    return 0
    return 0
}
func DownTouchInputToGameKeyEventAction__new_0() int64 {
    DownTouchInputToGameKeyEventAction__clinit()
    var this int64 = jnew(jcid_DownTouchInputToGameKeyEventAction, jsize_DownTouchInputToGameKeyEventAction)
    _ = this
    DownTouchInputToGameKeyEventAction__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_e3c822c0b7cc int64 = 0

