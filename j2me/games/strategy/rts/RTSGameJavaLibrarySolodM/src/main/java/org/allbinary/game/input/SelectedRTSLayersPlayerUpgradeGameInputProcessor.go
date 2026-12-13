// 
// AllBinary Open License Version 1 
// Copyright (c) 2003 AllBinary 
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

// jclass SelectedRTSLayersPlayerUpgradeGameInputProcessor extends SelectedRTSLayersPlayerGameInputProcessor
var SelectedRTSLayersPlayerUpgradeGameInputProcessor__sinit int64 = 0
func SelectedRTSLayersPlayerUpgradeGameInputProcessor__clinit() int64 {
    if (SelectedRTSLayersPlayerUpgradeGameInputProcessor__sinit != 0) {
        return 0
    }
    SelectedRTSLayersPlayerUpgradeGameInputProcessor__sinit = 1
    SelectedRTSLayersPlayerGameInputProcessor__clinit()
    return 0
    return 0
}
func SelectedRTSLayersPlayerUpgradeGameInputProcessor__initFields(this int64) int64 {
    return 0
    return 0
}
func SelectedRTSLayersPlayerUpgradeGameInputProcessor__init_1(this int64, p_selectedRTSLayersPlayerGameInput int64) int64 {
    var l_selectedRTSLayersPlayerGameInput int64 = p_selectedRTSLayersPlayerGameInput
    _ = l_selectedRTSLayersPlayerGameInput
        SelectedRTSLayersPlayerGameInputProcessor__init_1(this, l_selectedRTSLayersPlayerGameInput)
        if (jexc != 0) {
    return 0
    }
        SelectedRTSLayersPlayerUpgradeGameInputProcessor__initFields(this)
    return 0
    return 0
}
func SelectedRTSLayersPlayerUpgradeGameInputProcessor__new_1(p_selectedRTSLayersPlayerGameInput int64) int64 {
    SelectedRTSLayersPlayerUpgradeGameInputProcessor__clinit()
    var this int64 = jnew(jcid_SelectedRTSLayersPlayerUpgradeGameInputProcessor, jsize_SelectedRTSLayersPlayerUpgradeGameInputProcessor)
    _ = this
    SelectedRTSLayersPlayerUpgradeGameInputProcessor__init_1(this, p_selectedRTSLayersPlayerGameInput)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func SelectedRTSLayersPlayerUpgradeGameInputProcessor__m_processEvent_2__pOO(this int64, p_allbinaryLayerManager int64, p_gameKeyEvent int64) int64 {
    var l_allbinaryLayerManager int64 = p_allbinaryLayerManager
    _ = l_allbinaryLayerManager
    var l_gameKeyEvent int64 = p_gameKeyEvent
    _ = l_gameKeyEvent
        jm_upgrade_0(SelectedRTSLayersPlayerUpgradeGameInputProcessor__uget_selectedRTSLayersPlayerGameInput(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

