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
// jpackage org.allbinary.game.displayable.canvas

// jclass DemoLimitedCommandTextItemArrayFactory extends Object
// jfield DemoLimitedCommandTextItemArrayFactory commandTextItemArrayFactory
var DemoLimitedCommandTextItemArrayFactory__sinit int64 = 0
var DemoLimitedCommandTextItemArrayFactory__sv_instance int64 = 0
func DemoLimitedCommandTextItemArrayFactory__sget_instance() int64 {
    DemoLimitedCommandTextItemArrayFactory__clinit()
    return DemoLimitedCommandTextItemArrayFactory__sv_instance
    return 0
}
func DemoLimitedCommandTextItemArrayFactory__sset_instance(v int64) int64 {
    DemoLimitedCommandTextItemArrayFactory__clinit()
    DemoLimitedCommandTextItemArrayFactory__sv_instance = v
    return v
    return 0
}
func DemoLimitedCommandTextItemArrayFactory__clinit() int64 {
    if (DemoLimitedCommandTextItemArrayFactory__sinit != 0) {
        return 0
    }
    DemoLimitedCommandTextItemArrayFactory__sinit = 1
    Object__clinit()
    DemoLimitedCommandTextItemArrayFactory__sv_instance = DemoLimitedCommandTextItemArrayFactory__new_0()
    return 0
    return 0
}
func DemoLimitedCommandTextItemArrayFactory__initFields(this int64) int64 {
    DemoLimitedCommandTextItemArrayFactory__uset_commandTextItemArrayFactory(this, CommandTextItemArrayFactory__new_1(LimitCommandsVisitor__new_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func DemoLimitedCommandTextItemArrayFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return DemoLimitedCommandTextItemArrayFactory__initFields(this)
    return 0
}
func DemoLimitedCommandTextItemArrayFactory__new_0() int64 {
    DemoLimitedCommandTextItemArrayFactory__clinit()
    var this int64 = jnew(jcid_DemoLimitedCommandTextItemArrayFactory, jsize_DemoLimitedCommandTextItemArrayFactory)
    _ = this
    DemoLimitedCommandTextItemArrayFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func DemoLimitedCommandTextItemArrayFactory__s_getInstance_0() int64 {
    DemoLimitedCommandTextItemArrayFactory__clinit()
        return DemoLimitedCommandTextItemArrayFactory__sget_instance()
    return 0
    return 0
}
func DemoLimitedCommandTextItemArrayFactory__m_getCommandTextItemArrayFactory_0(this int64) int64 {
        return DemoLimitedCommandTextItemArrayFactory__uget_commandTextItemArrayFactory(this)
    return 0
    return 0
}

