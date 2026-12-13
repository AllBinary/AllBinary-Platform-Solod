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
// jpackage org.allbinary.media.audio

// jclass GameYouLoseSound extends CompositeSound
var GameYouLoseSound__sinit int64 = 0
var GameYouLoseSound__sv_soundInterface int64 = 0
func GameYouLoseSound__sget_soundInterface() int64 {
    GameYouLoseSound__clinit()
    return GameYouLoseSound__sv_soundInterface
    return 0
}
func GameYouLoseSound__sset_soundInterface(v int64) int64 {
    GameYouLoseSound__clinit()
    GameYouLoseSound__sv_soundInterface = v
    return v
    return 0
}
func GameYouLoseSound__clinit() int64 {
    if (GameYouLoseSound__sinit != 0) {
        return 0
    }
    GameYouLoseSound__sinit = 1
    CompositeSound__clinit()
    GameYouLoseSound__sv_soundInterface = GameYouLoseSound__new_0()
    return 0
    return 0
}
func GameYouLoseSound__initFields(this int64) int64 {
    return 0
    return 0
}
func GameYouLoseSound__init_0(this int64) int64 {
        CompositeSound__init_1(this, jr_literal(&jls_a1c1d6b4e3f1, "resource:/wav/youlose.wav"))
        if (jexc != 0) {
    return 0
    }
        GameYouLoseSound__initFields(this)
    return 0
    return 0
}
func GameYouLoseSound__new_0() int64 {
    GameYouLoseSound__clinit()
    var this int64 = jnew(jcid_GameYouLoseSound, jsize_GameYouLoseSound)
    _ = this
    GameYouLoseSound__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameYouLoseSound__s_getInstance_0() int64 {
    GameYouLoseSound__clinit()
        return GameYouLoseSound__sget_soundInterface()
    return 0
    return 0
}
var jls_a1c1d6b4e3f1 int64 = 0

