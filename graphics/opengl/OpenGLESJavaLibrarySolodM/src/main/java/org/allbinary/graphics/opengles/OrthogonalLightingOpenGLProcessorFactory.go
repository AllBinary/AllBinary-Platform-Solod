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
// jpackage org.allbinary.graphics.opengles

// jclass OrthogonalLightingOpenGLProcessorFactory extends Object
// jfield OrthogonalLightingOpenGLProcessorFactory sceneLightingOrthogonalModeOpenGLProcessor sceneLightsOrthogonalModeOpenGLProcessor
var OrthogonalLightingOpenGLProcessorFactory__sinit int64 = 0
var OrthogonalLightingOpenGLProcessorFactory__sv_instance int64 = 0
func OrthogonalLightingOpenGLProcessorFactory__sget_instance() int64 {
    OrthogonalLightingOpenGLProcessorFactory__clinit()
    return OrthogonalLightingOpenGLProcessorFactory__sv_instance
    return 0
}
func OrthogonalLightingOpenGLProcessorFactory__sset_instance(v int64) int64 {
    OrthogonalLightingOpenGLProcessorFactory__clinit()
    OrthogonalLightingOpenGLProcessorFactory__sv_instance = v
    return v
    return 0
}
func OrthogonalLightingOpenGLProcessorFactory__clinit() int64 {
    if (OrthogonalLightingOpenGLProcessorFactory__sinit != 0) {
        return 0
    }
    OrthogonalLightingOpenGLProcessorFactory__sinit = 1
    Object__clinit()
    OrthogonalLightingOpenGLProcessorFactory__sv_instance = OrthogonalLightingOpenGLProcessorFactory__new_0()
    return 0
    return 0
}
func OrthogonalLightingOpenGLProcessorFactory__initFields(this int64) int64 {
    OrthogonalLightingOpenGLProcessorFactory__uset_sceneLightingOrthogonalModeOpenGLProcessor(this, NullOpenGLProcessorFactory__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    OrthogonalLightingOpenGLProcessorFactory__uset_sceneLightsOrthogonalModeOpenGLProcessor(this, NullOpenGLProcessorFactory__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func OrthogonalLightingOpenGLProcessorFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return OrthogonalLightingOpenGLProcessorFactory__initFields(this)
    return 0
}
func OrthogonalLightingOpenGLProcessorFactory__new_0() int64 {
    OrthogonalLightingOpenGLProcessorFactory__clinit()
    var this int64 = jnew(jcid_OrthogonalLightingOpenGLProcessorFactory, jsize_OrthogonalLightingOpenGLProcessorFactory)
    _ = this
    OrthogonalLightingOpenGLProcessorFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func OrthogonalLightingOpenGLProcessorFactory__s_getInstance_0() int64 {
    OrthogonalLightingOpenGLProcessorFactory__clinit()
        return OrthogonalLightingOpenGLProcessorFactory__sget_instance()
    return 0
    return 0
}

