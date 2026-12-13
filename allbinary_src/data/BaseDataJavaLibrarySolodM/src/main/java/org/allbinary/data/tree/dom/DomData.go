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
// jpackage org.allbinary.data.tree.dom

// jclass DomData extends Object
var DomData__sinit int64 = 0
var DomData__sv_ID int64 = 0
func DomData__sget_ID() int64 {
    DomData__clinit()
    return DomData__sv_ID
    return 0
}
func DomData__sset_ID(v int64) int64 {
    DomData__clinit()
    DomData__sv_ID = v
    return v
    return 0
}
var DomData__sv_CHILD int64 = 0
func DomData__sget_CHILD() int64 {
    DomData__clinit()
    return DomData__sv_CHILD
    return 0
}
func DomData__sset_CHILD(v int64) int64 {
    DomData__clinit()
    DomData__sv_CHILD = v
    return v
    return 0
}
var DomData__sv_NAME int64 = 0
func DomData__sget_NAME() int64 {
    DomData__clinit()
    return DomData__sv_NAME
    return 0
}
func DomData__sset_NAME(v int64) int64 {
    DomData__clinit()
    DomData__sv_NAME = v
    return v
    return 0
}
var DomData__sv_VALUE int64 = 0
func DomData__sget_VALUE() int64 {
    DomData__clinit()
    return DomData__sv_VALUE
    return 0
}
func DomData__sset_VALUE(v int64) int64 {
    DomData__clinit()
    DomData__sv_VALUE = v
    return v
    return 0
}
var DomData__sv_INDEX int64 = 0
func DomData__sget_INDEX() int64 {
    DomData__clinit()
    return DomData__sv_INDEX
    return 0
}
func DomData__sset_INDEX(v int64) int64 {
    DomData__clinit()
    DomData__sv_INDEX = v
    return v
    return 0
}
func DomData__clinit() int64 {
    if (DomData__sinit != 0) {
        return 0
    }
    DomData__sinit = 1
    Object__clinit()
    DomData__sv_ID = jr_literal(&jls_939140d6406c, "id")
    DomData__sv_CHILD = jr_literal(&jls_0e46830b04c2, "child")
    DomData__sv_NAME = jr_literal(&jls_984fecde60a1, "name")
    DomData__sv_VALUE = jr_literal(&jls_4f27c382761c, "value")
    DomData__sv_INDEX = jr_literal(&jls_29d21d3a0b24, "index")
    return 0
    return 0
}
func DomData__initFields(this int64) int64 {
    return 0
    return 0
}
func DomData__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    DomData__initFields(this)
    return 0
    return 0
}
func DomData__new_0() int64 {
    DomData__clinit()
    var this int64 = jnew(jcid_DomData, jsize_DomData)
    _ = this
    DomData__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_939140d6406c int64 = 0
var jls_0e46830b04c2 int64 = 0
var jls_984fecde60a1 int64 = 0
var jls_4f27c382761c int64 = 0
var jls_29d21d3a0b24 int64 = 0

