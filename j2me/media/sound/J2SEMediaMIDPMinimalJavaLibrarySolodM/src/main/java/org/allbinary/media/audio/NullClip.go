// 
// AllBinary Open License Version 1 
// Copyright (c) 2025 AllBinary 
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
// jpackage org.allbinary.media.audio

// jclass NullClip extends Object implements Clip
var NullClip__sinit int64 = 0
var NullClip__sv_NULL_CONTROL int64 = 0
func NullClip__sget_NULL_CONTROL() int64 {
    NullClip__clinit()
    return NullClip__sv_NULL_CONTROL
    return 0
}
func NullClip__sset_NULL_CONTROL(v int64) int64 {
    NullClip__clinit()
    NullClip__sv_NULL_CONTROL = v
    return v
    return 0
}
func NullClip__clinit() int64 {
    if (NullClip__sinit != 0) {
        return 0
    }
    NullClip__sinit = 1
    Object__clinit()
    NullClip__sv_NULL_CONTROL = NullJ2SEControl__new_1(jgetf_MUTE(BooleanControl__sget_Type()))
    return 0
    return 0
}
func NullClip__initFields(this int64) int64 {
    return 0
    return 0
}
func NullClip__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return NullClip__initFields(this)
    return 0
}
func NullClip__new_0() int64 {
    NullClip__clinit()
    var this int64 = jnew(jcid_NullClip, jsize_NullClip)
    _ = this
    NullClip__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func NullClip__m_open_4__pOAII(this int64, p_format int64, p_data int64, p_offset int64, p_bufferSize int64) int64 {
    var l_format int64 = p_format
    _ = l_format
    var l_data int64 = p_data
    _ = l_data
    var l_offset int64 = p_offset
    _ = l_offset
    var l_bufferSize int64 = p_bufferSize
    _ = l_bufferSize
    return 0
    return 0
}
func NullClip__m_open_1__pO(this int64, p_stream int64) int64 {
    var l_stream int64 = p_stream
    _ = l_stream
    return 0
    return 0
}
func NullClip__m_getFrameLength_0(this int64) int64 {
        return 0
    return 0
    return 0
}
func NullClip__m_getMicrosecondLength_0(this int64) int64 {
        return 0
    return 0
    return 0
}
func NullClip__m_setFramePosition_1__pI(this int64, p_frames int64) int64 {
    var l_frames int64 = p_frames
    _ = l_frames
    return 0
    return 0
}
func NullClip__m_setMicrosecondPosition_1__pL(this int64, p_microseconds int64) int64 {
    var l_microseconds int64 = p_microseconds
    _ = l_microseconds
    return 0
    return 0
}
func NullClip__m_setLoopPoints_2__pII(this int64, p_start int64, p_end int64) int64 {
    var l_start int64 = p_start
    _ = l_start
    var l_end int64 = p_end
    _ = l_end
    return 0
    return 0
}
func NullClip__m_loop_1__pI(this int64, p_count int64) int64 {
    var l_count int64 = p_count
    _ = l_count
    return 0
    return 0
}
func NullClip__m_drain_0(this int64) int64 {
    return 0
    return 0
}
func NullClip__m_flush_0(this int64) int64 {
    return 0
    return 0
}
func NullClip__m_start_0(this int64) int64 {
    return 0
    return 0
}
func NullClip__m_stop_0(this int64) int64 {
    return 0
    return 0
}
func NullClip__m_isRunning_0(this int64) int64 {
        return 0
    return 0
    return 0
}
func NullClip__m_isActive_0(this int64) int64 {
        return 0
    return 0
    return 0
}
func NullClip__m_getFormat_0(this int64) int64 {
        return NullAudioFormat__sget_NULL_AUDIO_FORMAT()
    return 0
    return 0
}
func NullClip__m_getBufferSize_0(this int64) int64 {
        return 0
    return 0
    return 0
}
func NullClip__m_available_0(this int64) int64 {
        return 0
    return 0
    return 0
}
func NullClip__m_getFramePosition_0(this int64) int64 {
        return 0
    return 0
    return 0
}
func NullClip__m_getLongFramePosition_0(this int64) int64 {
        return 0
    return 0
    return 0
}
func NullClip__m_getMicrosecondPosition_0(this int64) int64 {
        return 0
    return 0
    return 0
}
func NullClip__m_getLevel_0(this int64) int64 {
        return jd(0.0)
    return 0
    return 0
}
func NullClip__m_getLineInfo_0(this int64) int64 {
        return Info__new_2(jr_classObject(jclass(this)), NullAudioFormat__sget_NULL_AUDIO_FORMAT())
    return 0
    return 0
}
func NullClip__m_open_0(this int64) int64 {
    return 0
    return 0
}
func NullClip__m_close_0(this int64) int64 {
    return 0
    return 0
}
func NullClip__m_isOpen_0(this int64) int64 {
        return 0
    return 0
    return 0
}
func NullClip__m_getControls_0(this int64) int64 {
        return jr_newArray(0)
    return 0
    return 0
}
func NullClip__m_isControlSupported_1__pO(this int64, p_control int64) int64 {
    var l_control int64 = p_control
    _ = l_control
        return 0
    return 0
    return 0
}
func NullClip__m_getControl_1__pO(this int64, p_control int64) int64 {
    var l_control int64 = p_control
    _ = l_control
        return NullClip__sget_NULL_CONTROL()
    return 0
    return 0
}
func NullClip__m_addLineListener_1__pO(this int64, p_listener int64) int64 {
    var l_listener int64 = p_listener
    _ = l_listener
    return 0
    return 0
}
func NullClip__m_removeLineListener_1__pO(this int64, p_listener int64) int64 {
    var l_listener int64 = p_listener
    _ = l_listener
    return 0
    return 0
}

