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
// jpackage org.allbinary.audio

// jclass AudioContentTypeDataFactory extends Object
// jfield AudioContentTypeDataFactory MIME_AUDIO_TONE MIME_AUDIO_AMR MIME_AUDIO_AMR_WB MIME_AUDIO_WAV MIME_AUDIO_MIDI MIME_AUDIO_SP_MIDI
var AudioContentTypeDataFactory__sinit int64 = 0
var AudioContentTypeDataFactory__sv_instance int64 = 0
func AudioContentTypeDataFactory__sget_instance() int64 {
    AudioContentTypeDataFactory__clinit()
    return AudioContentTypeDataFactory__sv_instance
    return 0
}
func AudioContentTypeDataFactory__sset_instance(v int64) int64 {
    AudioContentTypeDataFactory__clinit()
    AudioContentTypeDataFactory__sv_instance = v
    return v
    return 0
}
func AudioContentTypeDataFactory__clinit() int64 {
    if (AudioContentTypeDataFactory__sinit != 0) {
        return 0
    }
    AudioContentTypeDataFactory__sinit = 1
    Object__clinit()
    AudioContentTypeDataFactory__sv_instance = AudioContentTypeDataFactory__new_0()
    return 0
    return 0
}
func AudioContentTypeDataFactory__initFields(this int64) int64 {
    AudioContentTypeDataFactory__uset_MIME_AUDIO_TONE(this, AudioContentTypeData__new_1(jr_literal(&jls_4b32a13ef8bb, "audio/x-tone-seq")))
    if (jexc != 0) {
        return 0
    }
    AudioContentTypeDataFactory__uset_MIME_AUDIO_AMR(this, AudioContentTypeData__new_1(jr_literal(&jls_e413e058a6b7, "audio/amr")))
    if (jexc != 0) {
        return 0
    }
    AudioContentTypeDataFactory__uset_MIME_AUDIO_AMR_WB(this, AudioContentTypeData__new_1(jr_literal(&jls_6868d05c684e, "audio/amr-wb")))
    if (jexc != 0) {
        return 0
    }
    AudioContentTypeDataFactory__uset_MIME_AUDIO_WAV(this, AudioContentTypeData__new_1(jr_literal(&jls_2ac6dbddf21a, "audio/x-wav")))
    if (jexc != 0) {
        return 0
    }
    AudioContentTypeDataFactory__uset_MIME_AUDIO_MIDI(this, AudioContentTypeData__new_1(jr_literal(&jls_47fe3c444e35, "audio/midi")))
    if (jexc != 0) {
        return 0
    }
    AudioContentTypeDataFactory__uset_MIME_AUDIO_SP_MIDI(this, AudioContentTypeData__new_1(jr_literal(&jls_1100d8997e57, "audio/sp-midi")))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func AudioContentTypeDataFactory__s_getInstance_0() int64 {
    AudioContentTypeDataFactory__clinit()
        return AudioContentTypeDataFactory__sget_instance()
    return 0
    return 0
}
func AudioContentTypeDataFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    AudioContentTypeDataFactory__initFields(this)
    return 0
    return 0
}
func AudioContentTypeDataFactory__new_0() int64 {
    AudioContentTypeDataFactory__clinit()
    var this int64 = jnew(jcid_AudioContentTypeDataFactory, jsize_AudioContentTypeDataFactory)
    _ = this
    AudioContentTypeDataFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_4b32a13ef8bb int64 = 0
var jls_e413e058a6b7 int64 = 0
var jls_6868d05c684e int64 = 0
var jls_2ac6dbddf21a int64 = 0
var jls_47fe3c444e35 int64 = 0
var jls_1100d8997e57 int64 = 0

