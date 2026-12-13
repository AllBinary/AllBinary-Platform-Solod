//
// AllBinary Open License Version 1
// Copyright (c) 2026 AllBinary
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
// jpackage org.allbinary.game.displayable.canvas

// jclass InitGameProcessor extends Processor
// jfield InitGameProcessor gameCanvas
var InitGameProcessor__sinit int64 = 0
func InitGameProcessor__clinit() int64 {
    if (InitGameProcessor__sinit != 0) {
        return 0
    }
    InitGameProcessor__sinit = 1
    Processor__clinit()
    return 0
    return 0
}
func InitGameProcessor__initFields(this int64) int64 {
    return 0
    return 0
}
func InitGameProcessor__init_1(this int64, p_gameCanvas int64) int64 {
    var l_gameCanvas int64 = p_gameCanvas
    _ = l_gameCanvas
    Processor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    InitGameProcessor__initFields(this)
        InitGameProcessor__uset_gameCanvas(this, l_gameCanvas)
    return 0
    return 0
}
func InitGameProcessor__new_1(p_gameCanvas int64) int64 {
    InitGameProcessor__clinit()
    var this int64 = jnew(jcid_InitGameProcessor, jsize_InitGameProcessor)
    _ = this
    InitGameProcessor__init_1(this, p_gameCanvas)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func InitGameProcessor__m_process_0(this int64) int64 {
        if jt(jm_isInGame_0(ProgressCanvasFactory__s_getInstance_0())) {
            jm_setProcessGameProcessorInit_0(InitGameProcessor__uget_gameCanvas(this))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}

