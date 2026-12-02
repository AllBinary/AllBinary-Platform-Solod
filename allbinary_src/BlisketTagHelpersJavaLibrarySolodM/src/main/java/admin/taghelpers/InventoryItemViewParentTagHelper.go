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
// jpackage admin.taghelpers
// jclass InventoryItemViewParentTagHelper extends Object
var InventoryItemViewParentTagHelper__sinit int64 = 0
var InventoryItemViewParentTagHelper__sv_instance int64 = 0
func InventoryItemViewParentTagHelper__sget_instance() int64 {
	InventoryItemViewParentTagHelper__clinit()
	return InventoryItemViewParentTagHelper__sv_instance
	return 0
}
func InventoryItemViewParentTagHelper__sset_instance(v int64) int64 {
	InventoryItemViewParentTagHelper__clinit()
	InventoryItemViewParentTagHelper__sv_instance = v
	return v
	return 0
}
func InventoryItemViewParentTagHelper__clinit() int64 {
	if (InventoryItemViewParentTagHelper__sinit != 0) {
		return 0
	}
	InventoryItemViewParentTagHelper__sinit = 1
	Object__clinit()
	InventoryItemViewParentTagHelper__sv_instance = InventoryItemViewParentTagHelper__new_0()
	return 0
	return 0
}
func InventoryItemViewParentTagHelper__initFields(this int64) int64 {
	return 0
	return 0
}
func InventoryItemViewParentTagHelper__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return InventoryItemViewParentTagHelper__initFields(this)
	return 0
}
func InventoryItemViewParentTagHelper__new_0() int64 {
	InventoryItemViewParentTagHelper__clinit()
	var this int64 = jnew(jcid_InventoryItemViewParentTagHelper, jsize_InventoryItemViewParentTagHelper)
	_ = this
	InventoryItemViewParentTagHelper__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InventoryItemViewParentTagHelper__s_getInstance_0() int64 {
	InventoryItemViewParentTagHelper__clinit()
	return InventoryItemViewParentTagHelper__sget_instance()
	return 0
	return 0
}
func InventoryItemViewParentTagHelper__m_getInventoryItemView_1__pO(this int64, p_inventoryTag int64) int64 {
	var l_inventoryTag int64 = p_inventoryTag
	_ = l_inventoryTag
	if jt(jb((l_inventoryTag != 0))) {
		jm_checkForValidationViewHelper_1__hU(this, jm_getHelper_0(l_inventoryTag))
		if (jexc != 0) {
			return 0
		}
		var l_validationViewHelper int64 = jm_getHelper_0(l_inventoryTag)
		_ = l_validationViewHelper
		if (jexc != 0) {
			return 0
		}
		var l_viewObject int64 = jm_getViewObject_0(l_validationViewHelper)
		_ = l_viewObject
		if (jexc != 0) {
			return 0
		}
		if jt(jb((jm_getTypeId_0(l_viewObject) != InventoryItemView__sget_TYPE_ID()))) {
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_ac7eee3d48ef, "Must have "))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_3de41b7d92a3, "InventoryItemView and not: "))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_classNameOf(jm_getHelper_0(l_inventoryTag)))
			if (jexc != 0) {
				return 0
			}
			jthrow(Exception__new_1(jm_toString_0(l_stringBuffer)))
			if (jexc != 0) {
				return 0
			}
		}
		return l_viewObject
	} else {
		jthrow(Exception__new_1(jr_literal(&jls_5c016ff91a8c, "Must have parent tag.")))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func InventoryItemViewParentTagHelper__m_getDownloadableInventoryItemView_1__pO(this int64, p_inventoryTag int64) int64 {
	var l_inventoryTag int64 = p_inventoryTag
	_ = l_inventoryTag
	if jt(jb((l_inventoryTag != 0))) {
		jm_checkForValidationViewHelper_1__hU(this, jm_getHelper_0(l_inventoryTag))
		if (jexc != 0) {
			return 0
		}
		var l_validationViewHelper int64 = jm_getHelper_0(l_inventoryTag)
		_ = l_validationViewHelper
		if (jexc != 0) {
			return 0
		}
		var l_viewObject int64 = jm_getViewObject_0(l_validationViewHelper)
		_ = l_viewObject
		if (jexc != 0) {
			return 0
		}
		if jt(jb((jm_getTypeId_0(l_viewObject) != DownloadableInventoryItemView__sget_TYPE_ID()))) {
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_ac7eee3d48ef, "Must have "))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_b6797b8753cf, "DownloadableInventoryItemView and not: "))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_classNameOf(jm_getHelper_0(l_inventoryTag)))
			if (jexc != 0) {
				return 0
			}
			jthrow(Exception__new_1(jm_toString_0(l_stringBuffer)))
			if (jexc != 0) {
				return 0
			}
		}
		return l_viewObject
	} else {
		jthrow(Exception__new_1(jr_literal(&jls_5c016ff91a8c, "Must have parent tag.")))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func InventoryItemViewParentTagHelper__m_getRequestMapInterface_1__pO(this int64, p_inventoryTag int64) int64 {
	var l_inventoryTag int64 = p_inventoryTag
	_ = l_inventoryTag
	if jt(jb((l_inventoryTag != 0))) {
		jm_checkForValidationViewHelper_1__hU(this, jm_getHelper_0(l_inventoryTag))
		if (jexc != 0) {
			return 0
		}
		var l_validationViewHelper int64 = jm_getHelper_0(l_inventoryTag)
		_ = l_validationViewHelper
		if (jexc != 0) {
			return 0
		}
		var l_viewObject int64 = jm_getViewObject_0(l_validationViewHelper)
		_ = l_viewObject
		if (jexc != 0) {
			return 0
		}
		if jt(jb((jt(jb((jm_getTypeId_0(l_viewObject) != InventoryItemView__sget_TYPE_ID()))) && jt(jb((jm_getTypeId_0(l_viewObject) != DownloadableInventoryItemView__sget_TYPE_ID())))))) {
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_ac7eee3d48ef, "Must have "))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_1870a3cc5758, "specific TYPE_ID and not: "))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_classNameOf(jm_getHelper_0(l_inventoryTag)))
			if (jexc != 0) {
				return 0
			}
			jthrow(Exception__new_1(jm_toString_0(l_stringBuffer)))
			if (jexc != 0) {
				return 0
			}
		}
		return l_viewObject
	} else {
		jthrow(Exception__new_1(jr_literal(&jls_5c016ff91a8c, "Must have parent tag.")))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func InventoryItemViewParentTagHelper__m_checkForValidationViewHelper_1__pO(this int64, p_helperObject int64) int64 {
	var l_helperObject int64 = p_helperObject
	_ = l_helperObject
	if jt(jnot((jb(jisa(jclass(l_helperObject), jcid_ValidationViewHelper))))) {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_ac7eee3d48ef, "Must have "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_f6f18c5929d8, "ValidationViewHelper"))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_84085e60d3e5, "and not: "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_classNameOf(l_helperObject))
		if (jexc != 0) {
			return 0
		}
		jthrow(Exception__new_1(jm_toString_0(l_stringBuffer)))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
var jls_ac7eee3d48ef int64 = 0
var jls_3de41b7d92a3 int64 = 0
var jls_5c016ff91a8c int64 = 0
var jls_b6797b8753cf int64 = 0
var jls_1870a3cc5758 int64 = 0
var jls_f6f18c5929d8 int64 = 0
var jls_84085e60d3e5 int64 = 0

