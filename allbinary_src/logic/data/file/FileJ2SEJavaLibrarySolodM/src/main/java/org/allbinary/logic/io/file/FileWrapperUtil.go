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

// jclass FileWrapperUtil extends Object
var FileWrapperUtil__sinit int64 = 0
func FileWrapperUtil__clinit() int64 {
    if (FileWrapperUtil__sinit != 0) {
        return 0
    }
    FileWrapperUtil__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func FileWrapperUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func FileWrapperUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return FileWrapperUtil__initFields(this)
    return 0
}
func FileWrapperUtil__new_0() int64 {
    FileWrapperUtil__clinit()
    var this int64 = jnew(jcid_FileWrapperUtil, jsize_FileWrapperUtil)
    _ = this
    FileWrapperUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func FileWrapperUtil__s_wrapFiles_1__pA(p_files int64) int64 {
    FileWrapperUtil__clinit()
    var l_files int64 = p_files
    _ = l_files
        for {
            var l_abFileArray int64 = jr_newArray(jr_alen(l_files))
            _ = l_abFileArray
            if (jexc != 0) {
    break
    }
            {
                var l_index int64 = ji(jr_alen(l_files) - 1)
            _ = l_index
                var jfirst_N67319 bool = true
_ = jfirst_N67319
                for {
                    if (!jfirst_N67319) {
                        l_index = ji(l_index - 1)
                    }
                    jfirst_N67319 = false
                    if (!jt(jb(l_index >= 0))) {
                        break
                    }
                jr_aset(l_abFileArray, l_index, AbFile__new_1(jr_aget(l_files, l_index)))
                if (jexc != 0) {
    break
    }
                }
            }
            if (jexc != 0) {
    break
    }
            return l_abFileArray
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            PreLogUtil__s_putSE_4__hSSSU(jr_literal(&jls_7eaef5321a68, "Exception Wrapping Files"), jr_literal(&jls_609ae495709b, "FileWrapperUtil"), jr_literal(&jls_35eee667356e, "wrapFiles"), l_e)
            if (jexc != 0) {
    return 0
    }
            return jr_newArray(0)
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func FileWrapperUtil__s_wrapFile_1__pO(p_file int64) int64 {
    FileWrapperUtil__clinit()
    var l_file int64 = p_file
    _ = l_file
        for {
            return AbFile__new_1(l_file)
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            PreLogUtil__s_putSE_4__hSSSU(jr_literal(&jls_495b0b9e5fe1, "Exception Wrapping File"), jr_literal(&jls_609ae495709b, "FileWrapperUtil"), jr_literal(&jls_f0eaf03a6247, "wrapFile"), l_e)
            if (jexc != 0) {
    return 0
    }
            return AbFile__sget_NULL_FILE()
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_7eaef5321a68 int64 = 0
var jls_609ae495709b int64 = 0
var jls_35eee667356e int64 = 0
var jls_495b0b9e5fe1 int64 = 0
var jls_f0eaf03a6247 int64 = 0

