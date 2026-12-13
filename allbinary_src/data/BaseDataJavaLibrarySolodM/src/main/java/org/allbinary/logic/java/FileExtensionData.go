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
// jpackage org.allbinary.logic.java

// jclass FileExtensionData extends Object
// jfield FileExtensionData DOT_JAVA_SOURCE JAVA_SOURCE
var FileExtensionData__sinit int64 = 0
var FileExtensionData__sv_instance int64 = 0
func FileExtensionData__sget_instance() int64 {
    FileExtensionData__clinit()
    return FileExtensionData__sv_instance
    return 0
}
func FileExtensionData__sset_instance(v int64) int64 {
    FileExtensionData__clinit()
    FileExtensionData__sv_instance = v
    return v
    return 0
}
func FileExtensionData__clinit() int64 {
    if (FileExtensionData__sinit != 0) {
        return 0
    }
    FileExtensionData__sinit = 1
    Object__clinit()
    FileExtensionData__sv_instance = FileExtensionData__new_0()
    return 0
    return 0
}
func FileExtensionData__initFields(this int64) int64 {
    FileExtensionData__uset_DOT_JAVA_SOURCE(this, jr_literal(&jls_d67d7ca93cb1, ".java"))
    if (jexc != 0) {
        return 0
    }
    FileExtensionData__uset_JAVA_SOURCE(this, jr_literal(&jls_dbe1d714f383, "java"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func FileExtensionData__s_getInstance_0() int64 {
    FileExtensionData__clinit()
        return FileExtensionData__sget_instance()
    return 0
    return 0
}
func FileExtensionData__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    FileExtensionData__initFields(this)
    return 0
    return 0
}
func FileExtensionData__new_0() int64 {
    FileExtensionData__clinit()
    var this int64 = jnew(jcid_FileExtensionData, jsize_FileExtensionData)
    _ = this
    FileExtensionData__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_d67d7ca93cb1 int64 = 0
var jls_dbe1d714f383 int64 = 0

