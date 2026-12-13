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
// jpackage org.allbinary.game.midlet

// jclass SpecialDemoGameMidlet extends DemoGameMidlet
var SpecialDemoGameMidlet__sinit int64 = 0
func SpecialDemoGameMidlet__clinit() int64 {
    if (SpecialDemoGameMidlet__sinit != 0) {
        return 0
    }
    SpecialDemoGameMidlet__sinit = 1
    DemoGameMidlet__clinit()
    return 0
    return 0
}
func SpecialDemoGameMidlet__initFields(this int64) int64 {
    return 0
    return 0
}
func SpecialDemoGameMidlet__init_4(this int64, p_clientInformationFactory int64, p_licenseLoadingType int64, p_demoSetupFactory int64, p_licenseCheckRunnableFactory int64) int64 {
    var l_clientInformationFactory int64 = p_clientInformationFactory
    _ = l_clientInformationFactory
    var l_licenseLoadingType int64 = p_licenseLoadingType
    _ = l_licenseLoadingType
    var l_demoSetupFactory int64 = p_demoSetupFactory
    _ = l_demoSetupFactory
    var l_licenseCheckRunnableFactory int64 = p_licenseCheckRunnableFactory
    _ = l_licenseCheckRunnableFactory
        DemoGameMidlet__init_1(this, l_clientInformationFactory)
        if (jexc != 0) {
    return 0
    }
        SpecialDemoGameMidlet__initFields(this)
    return 0
    return 0
}
func SpecialDemoGameMidlet__new_4(p_clientInformationFactory int64, p_licenseLoadingType int64, p_demoSetupFactory int64, p_licenseCheckRunnableFactory int64) int64 {
    SpecialDemoGameMidlet__clinit()
    var this int64 = jnew(jcid_SpecialDemoGameMidlet, jsize_SpecialDemoGameMidlet)
    _ = this
    SpecialDemoGameMidlet__init_4(this, p_clientInformationFactory, p_licenseLoadingType, p_demoSetupFactory, p_licenseCheckRunnableFactory)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func SpecialDemoGameMidlet__m_initView_0(this int64) int64 {
    return 0
    return 0
}
func SpecialDemoGameMidlet__m_preInit_0(this int64) int64 {
        jm_init_0(LicenseServerInitFileUtil__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

