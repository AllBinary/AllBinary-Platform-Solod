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
// jpackage org.allbinary.game.input

// jclass GameInputProcessorUtil extends Object
var GameInputProcessorUtil__sinit int64 = 0
func GameInputProcessorUtil__clinit() int64 {
    if (GameInputProcessorUtil__sinit != 0) {
        return 0
    }
    GameInputProcessorUtil__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func GameInputProcessorUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func GameInputProcessorUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return GameInputProcessorUtil__initFields(this)
    return 0
}
func GameInputProcessorUtil__new_0() int64 {
    GameInputProcessorUtil__clinit()
    var this int64 = jnew(jcid_GameInputProcessorUtil, jsize_GameInputProcessorUtil)
    _ = this
    GameInputProcessorUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameInputProcessorUtil__s_init_1__pA(p_inputProcessorArray int64) int64 {
    GameInputProcessorUtil__clinit()
    var l_inputProcessorArray int64 = p_inputProcessorArray
    _ = l_inputProcessorArray
        var l_noInputProcessor int64 = GameInputProcessor__s_getInstance_0()
        _ = l_noInputProcessor
        if (jexc != 0) {
    return 0
    }
        var l_total int64 = jgetf_MAX(InputFactory__s_getInstance_0())
        _ = l_total
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N66597 bool = true
_ = jfirst_N66597
            for {
                if (!jfirst_N66597) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N66597 = false
                if (!jt(jb(l_index < l_total))) {
                    break
                }
            var l_inputProcessorCanBeNull int64 = jr_aget(l_inputProcessorArray, l_index)
            _ = l_inputProcessorCanBeNull
            if (jexc != 0) {
    break
    }
            if jt(jb(l_inputProcessorCanBeNull == 0)) {
                jr_aset(l_inputProcessorArray, l_index, l_noInputProcessor)
                if (jexc != 0) {
    break
    }
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

