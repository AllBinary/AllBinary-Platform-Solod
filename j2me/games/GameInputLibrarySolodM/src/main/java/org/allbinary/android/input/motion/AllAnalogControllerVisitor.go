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
// jpackage org.allbinary.android.input.motion

// jclass AllAnalogControllerVisitor extends AnalogControllerVisitor
var AllAnalogControllerVisitor__sinit int64 = 0
func AllAnalogControllerVisitor__clinit() int64 {
    if (AllAnalogControllerVisitor__sinit != 0) {
        return 0
    }
    AllAnalogControllerVisitor__sinit = 1
    AnalogControllerVisitor__clinit()
    return 0
    return 0
}
func AllAnalogControllerVisitor__initFields(this int64) int64 {
    return 0
    return 0
}
func AllAnalogControllerVisitor__init_0(this int64) int64 {
    AnalogControllerVisitor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return AllAnalogControllerVisitor__initFields(this)
    return 0
}
func AllAnalogControllerVisitor__new_0() int64 {
    AllAnalogControllerVisitor__clinit()
    var this int64 = jnew(jcid_AllAnalogControllerVisitor, jsize_AllAnalogControllerVisitor)
    _ = this
    AllAnalogControllerVisitor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AllAnalogControllerVisitor__m_process_2__pOO(this int64, p_allbinaryLayerManager int64, p_analogLocationInputProcessor int64) int64 {
    var l_allbinaryLayerManager int64 = p_allbinaryLayerManager
    _ = l_allbinaryLayerManager
    var l_analogLocationInputProcessor int64 = p_analogLocationInputProcessor
    _ = l_analogLocationInputProcessor
        var l_analogLocationInputList int64 = jm_getList_0(AnalogLocationInputFactory__s_getInstance_0())
        _ = l_analogLocationInputList
        if (jexc != 0) {
    return 0
    }
        var l_analogLocationInput int64 = 0
        _ = l_analogLocationInput
        {
            var l_index int64 = ji(jm_size_0(l_analogLocationInputList) - 1)
        _ = l_index
            var jfirst_N68345 bool = true
_ = jfirst_N68345
            for {
                if (!jfirst_N68345) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N68345 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            l_analogLocationInput = jm_get_1__hI(l_analogLocationInputList, l_index)
            if (jexc != 0) {
    break
    }
            jm_process_2__hOO__xAllBinaryLayerManager_AnalogLocationInput(l_analogLocationInputProcessor, l_allbinaryLayerManager, l_analogLocationInput)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

