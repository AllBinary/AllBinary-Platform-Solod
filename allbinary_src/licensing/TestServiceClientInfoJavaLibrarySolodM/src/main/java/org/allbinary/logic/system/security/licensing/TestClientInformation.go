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
// jpackage org.allbinary.logic.system.security.licensing
// jclass TestClientInformation extends AbeClientInformation
var TestClientInformation__sinit int64 = 0
func TestClientInformation__clinit() int64 {
	if (TestClientInformation__sinit != 0) {
		return 0
	}
	TestClientInformation__sinit = 1
	AbeClientInformation__clinit()
	return 0
	return 0
}
func TestClientInformation__initFields(this int64) int64 {
	return 0
	return 0
}
func TestClientInformation__init_0(this int64) int64 {
	AbeClientInformation__init_4(this, jr_literal(&jls_4bf44d28f70d, "Test App Name"), jr_literal(&jls_20fd2a7ccb36, "0.0.1"), jr_literal(&jls_3543b98ceeb0, "Test App Name 0.0.1"), jr_literal(&jls_170c5c83e250, "TA"))
	if (jexc != 0) {
		return 0
	}
	TestClientInformation__initFields(this)
	return 0
	return 0
}
func TestClientInformation__new_0() int64 {
	TestClientInformation__clinit()
	var this int64 = jnew(jcid_TestClientInformation, jsize_TestClientInformation)
	_ = this
	TestClientInformation__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_4bf44d28f70d int64 = 0
var jls_20fd2a7ccb36 int64 = 0
var jls_3543b98ceeb0 int64 = 0
var jls_170c5c83e250 int64 = 0

