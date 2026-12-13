// 
// AllBinary Open License Version 1 
// Copyright (c) 2022 AllBinary 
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
// jpackage org.allbinary

// jclass DisposalUtil extends Object
// jfield DisposalUtil commonStrings
var DisposalUtil__sinit int64 = 0
var DisposalUtil__sv_instance int64 = 0
func DisposalUtil__sget_instance() int64 {
    DisposalUtil__clinit()
    return DisposalUtil__sv_instance
    return 0
}
func DisposalUtil__sset_instance(v int64) int64 {
    DisposalUtil__clinit()
    DisposalUtil__sv_instance = v
    return v
    return 0
}
func DisposalUtil__clinit() int64 {
    if (DisposalUtil__sinit != 0) {
        return 0
    }
    DisposalUtil__sinit = 1
    Object__clinit()
    DisposalUtil__sv_instance = DisposalUtil__new_0()
    return 0
    return 0
}
func DisposalUtil__initFields(this int64) int64 {
    DisposalUtil__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func DisposalUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return DisposalUtil__initFields(this)
    return 0
}
func DisposalUtil__new_0() int64 {
    DisposalUtil__clinit()
    var this int64 = jnew(jcid_DisposalUtil, jsize_DisposalUtil)
    _ = this
    DisposalUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func DisposalUtil__s_getInstance_0() int64 {
    DisposalUtil__clinit()
        return DisposalUtil__sget_instance()
    return 0
    return 0
}
func DisposalUtil__m_disposeImage_1__pO(this int64, p_image int64) int64 {
    var l_image int64 = p_image
    _ = l_image
        if jt(jb(l_image == 0)) {
            return 0
        }
        if jt(jm_isMutable_0(l_image)) {
            var l_mutableImage int64 = l_image
            _ = l_mutableImage
            jm_disposeResource_1__hO__xResource(this, jm_getImage_0(l_mutableImage))
            if (jexc != 0) {
    return 0
    }
        } else {
        }
    return 0
    return 0
}
func DisposalUtil__m_disposeResource_1__pO(this int64, p_resource int64) int64 {
    var l_resource int64 = p_resource
    _ = l_resource
        if jt(jnot(jm_isDisposed_0(l_resource))) {
            jr_println(jgetf_CLOSE(DisposalUtil__uget_commonStrings(this)))
            if (jexc != 0) {
    return 0
    }
            jm_dispose_0(l_resource)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}

