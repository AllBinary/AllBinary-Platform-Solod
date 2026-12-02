//
// *
// * AllBinary Open License Version 1
// * Copyright (c) 2022 AllBinary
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
// jpackage org.allbinary.graphics.displayable.screen
// jclass AboutPaintableFactory extends Object
// jfield AboutPaintableFactory paintableArray
var AboutPaintableFactory__sinit int64 = 0
var AboutPaintableFactory__sv_instance int64 = 0
func AboutPaintableFactory__sget_instance() int64 {
	AboutPaintableFactory__clinit()
	return AboutPaintableFactory__sv_instance
	return 0
}
func AboutPaintableFactory__sset_instance(v int64) int64 {
	AboutPaintableFactory__clinit()
	AboutPaintableFactory__sv_instance = v
	return v
	return 0
}
func AboutPaintableFactory__clinit() int64 {
	if (AboutPaintableFactory__sinit != 0) {
		return 0
	}
	AboutPaintableFactory__sinit = 1
	Object__clinit()
	AboutPaintableFactory__sv_instance = AboutPaintableFactory__new_0()
	return 0
	return 0
}
func AboutPaintableFactory__initFields(this int64) int64 {
	AboutPaintableFactory__uset_paintableArray(this, jr_aput(jr_newArray(1), 0, NullPaintable__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AboutPaintableFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return AboutPaintableFactory__initFields(this)
	return 0
}
func AboutPaintableFactory__new_0() int64 {
	AboutPaintableFactory__clinit()
	var this int64 = jnew(jcid_AboutPaintableFactory, jsize_AboutPaintableFactory)
	_ = this
	AboutPaintableFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AboutPaintableFactory__s_getInstance_0() int64 {
	AboutPaintableFactory__clinit()
	return AboutPaintableFactory__sget_instance()
	return 0
	return 0
}

