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
// jpackage org.allbinary.graphics

// jclass RelativeRelationship extends Object
// jfield RelativeRelationship typesAllowedList x y z
var RelativeRelationship__sinit int64 = 0
var RelativeRelationship__sv_NULL_RELATIVE_RELATIONSHIP int64 = 0
func RelativeRelationship__sget_NULL_RELATIVE_RELATIONSHIP() int64 {
    RelativeRelationship__clinit()
    return RelativeRelationship__sv_NULL_RELATIVE_RELATIONSHIP
    return 0
}
func RelativeRelationship__sset_NULL_RELATIVE_RELATIONSHIP(v int64) int64 {
    RelativeRelationship__clinit()
    RelativeRelationship__sv_NULL_RELATIVE_RELATIONSHIP = v
    return v
    return 0
}
func RelativeRelationship__clinit() int64 {
    if (RelativeRelationship__sinit != 0) {
        return 0
    }
    RelativeRelationship__sinit = 1
    Object__clinit()
    RelativeRelationship__sv_NULL_RELATIVE_RELATIONSHIP = RelativeRelationship__new_2(jgetf_ZERO_ZERO(PointFactory__s_getInstance_0()), jm_getImmutableInstance_0(BasicArrayListUtil__s_getInstance_0()))
    return 0
    return 0
}
func RelativeRelationship__initFields(this int64) int64 {
    return 0
    return 0
}
func RelativeRelationship__init_2(this int64, p_point int64, p_typesAllowedList int64) int64 {
    var l_point int64 = p_point
    _ = l_point
    var l_typesAllowedList int64 = p_typesAllowedList
    _ = l_typesAllowedList
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    RelativeRelationship__initFields(this)
        RelativeRelationship__uset_x(this, jm_getX_0(l_point))
        if (jexc != 0) {
    return 0
    }
        RelativeRelationship__uset_y(this, jm_getY_0(l_point))
        if (jexc != 0) {
    return 0
    }
        RelativeRelationship__uset_z(this, jm_getZ_0(l_point))
        if (jexc != 0) {
    return 0
    }
        RelativeRelationship__uset_typesAllowedList(this, l_typesAllowedList)
    return 0
    return 0
}
func RelativeRelationship__new_2(p_point int64, p_typesAllowedList int64) int64 {
    RelativeRelationship__clinit()
    var this int64 = jnew(jcid_RelativeRelationship, jsize_RelativeRelationship)
    _ = this
    RelativeRelationship__init_2(this, p_point, p_typesAllowedList)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func RelativeRelationship__m_getX_0(this int64) int64 {
        return RelativeRelationship__uget_x(this)
    return 0
    return 0
}
func RelativeRelationship__m_getY_0(this int64) int64 {
        return RelativeRelationship__uget_y(this)
    return 0
    return 0
}
func RelativeRelationship__m_getZ_0(this int64) int64 {
        return RelativeRelationship__uget_z(this)
    return 0
    return 0
}
func RelativeRelationship__m_getTypesAllowedList_0(this int64) int64 {
        return RelativeRelationship__uget_typesAllowedList(this)
    return 0
    return 0
}
func RelativeRelationship__m_setTypesAllowedList_1__pO(this int64, p_typesAllowedList int64) int64 {
    var l_typesAllowedList int64 = p_typesAllowedList
    _ = l_typesAllowedList
        RelativeRelationship__uset_typesAllowedList(this, l_typesAllowedList)
    return 0
    return 0
}

