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
// jpackage org.allbinary.logic.io.file

// jclass FilePathData extends Object
// jfield FilePathData SEPARATORCHAR PATH_START
var FilePathData__sinit int64 = 0
var FilePathData__sv_instance int64 = 0
func FilePathData__sget_instance() int64 {
    FilePathData__clinit()
    return FilePathData__sv_instance
    return 0
}
func FilePathData__sset_instance(v int64) int64 {
    FilePathData__clinit()
    FilePathData__sv_instance = v
    return v
    return 0
}
func FilePathData__clinit() int64 {
    if (FilePathData__sinit != 0) {
        return 0
    }
    FilePathData__sinit = 1
    Object__clinit()
    FilePathData__sv_instance = FilePathData__new_0()
    return 0
    return 0
}
func FilePathData__initFields(this int64) int64 {
    FilePathData__uset_SEPARATORCHAR(this, File__sget_separatorChar())
    if (jexc != 0) {
        return 0
    }
    FilePathData__uset_PATH_START(this, File__sget_separator())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func FilePathData__s_getInstance_0() int64 {
    FilePathData__clinit()
        return FilePathData__sget_instance()
    return 0
    return 0
}
func FilePathData__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    FilePathData__initFields(this)
        if jt(jb(File__sget_separatorChar() == 92)) {
            FilePathData__uset_PATH_START(this, jr_concat(File__sget_separator(), File__sget_separator()))
        }
    return 0
    return 0
}
func FilePathData__new_0() int64 {
    FilePathData__clinit()
    var this int64 = jnew(jcid_FilePathData, jsize_FilePathData)
    _ = this
    FilePathData__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}

