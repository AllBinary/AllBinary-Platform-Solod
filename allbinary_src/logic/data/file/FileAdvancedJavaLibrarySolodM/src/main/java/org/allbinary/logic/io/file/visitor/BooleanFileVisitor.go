//
// *
// * AllBinary Open License Version 1
// * Copyright (c) 2011 AllBinary
// * 
// * By agreeing to this license you and any business entity you represent are
// * legally bound to the AllBinary Open License Version 1 legal agreement.
// * 
// * You may obtain the AllBinary Open License Version 1 legal agreement from
// * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// * 
// * Created By: Travis Berthelot
// *  
// 
// Generated Code Do Not Modify
// jpackage org.allbinary.logic.io.file.visitor
// jclass BooleanFileVisitor extends Object implements VisitorInterface
// jfield BooleanFileVisitor commonStrings filterStringBasicArrayList
var BooleanFileVisitor__sinit int64 = 0
func BooleanFileVisitor__clinit() int64 {
	if (BooleanFileVisitor__sinit != 0) {
		return 0
	}
	BooleanFileVisitor__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func BooleanFileVisitor__initFields(this int64) int64 {
	BooleanFileVisitor__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BooleanFileVisitor__init_1(this int64, p_filterStringBasicArrayList int64) int64 {
	var l_filterStringBasicArrayList int64 = p_filterStringBasicArrayList
	_ = l_filterStringBasicArrayList
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BooleanFileVisitor__initFields(this)
	jm_setFilterStringBasicArrayList_1__hO(this, l_filterStringBasicArrayList)
	if (jexc != 0) {
		return 0
	}
	PreLogUtil__s_put_3__hSOS(jr_concat(jr_literal(&jls_3505b484a062, "Filter BasicArrayList: "), jm_toString_0(jm_getFilterStringBasicArrayList_0(this))), this, jgetf_CONSTRUCTOR(BooleanFileVisitor__uget_commonStrings(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BooleanFileVisitor__new_1(p_filterStringBasicArrayList int64) int64 {
	BooleanFileVisitor__clinit()
	var this int64 = jnew(jcid_BooleanFileVisitor, jsize_BooleanFileVisitor)
	_ = this
	BooleanFileVisitor__init_1(this, p_filterStringBasicArrayList)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BooleanFileVisitor__m_visit_1__pO(this int64, p_anyType int64) int64 {
	var l_anyType int64 = p_anyType
	_ = l_anyType
	return jm_visit_1__hO(this, l_anyType)
	return 0
	return 0
}
func BooleanFileVisitor__m_visit_1__pO(this int64, p_file int64) int64 {
	var l_file int64 = p_file
	_ = l_file
	var l_list int64 = jm_getFilterStringBasicArrayList_0(this)
	_ = l_list
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_list)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	var l_nextFileFilterString int64 = 0
	_ = l_nextFileFilterString
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N68408 bool = true
		_ = jfirst_N68408
		for {
			if (!jfirst_N68408) {
				l_index = ji((l_index + 1))
			}
			jfirst_N68408 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			l_nextFileFilterString = jm_get_1__hI(l_list, l_index)
			if (jexc != 0) {
				break
			}
			if jt(jm_booleanValue_0(jm_visit_2__hOS(this, l_file, l_nextFileFilterString))) {
				return 1
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
	return 0
}
func BooleanFileVisitor__m_getFilterStringBasicArrayList_0(this int64) int64 {
	return BooleanFileVisitor__uget_filterStringBasicArrayList(this)
	return 0
	return 0
}
func BooleanFileVisitor__m_setFilterStringBasicArrayList_1__pO(this int64, p_filterStringBasicArrayList int64) int64 {
	var l_filterStringBasicArrayList int64 = p_filterStringBasicArrayList
	_ = l_filterStringBasicArrayList
	BooleanFileVisitor__uset_filterStringBasicArrayList(this, l_filterStringBasicArrayList)
	return 0
	return 0
}
func BooleanFileVisitor__m_visit_2__pOS(this int64, p_file int64, p_fileNameString int64) int64 {
	var l_file int64 = p_file
	_ = l_file
	var l_fileNameString int64 = p_fileNameString
	_ = l_fileNameString
	return 0
	return 0
	return 0
}
var jls_3505b484a062 int64 = 0

