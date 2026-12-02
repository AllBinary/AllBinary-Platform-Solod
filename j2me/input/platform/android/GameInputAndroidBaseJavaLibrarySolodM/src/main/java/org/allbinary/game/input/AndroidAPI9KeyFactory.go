// Generated Code Do Not Modify
// jpackage org.allbinary.game.input
// jclass AndroidAPI9KeyFactory extends AndroidKeyFactory
var AndroidAPI9KeyFactory__sinit int64 = 0
var AndroidAPI9KeyFactory__sv_instance int64 = 0
func AndroidAPI9KeyFactory__sget_instance() int64 {
	AndroidAPI9KeyFactory__clinit()
	return AndroidAPI9KeyFactory__sv_instance
	return 0
}
func AndroidAPI9KeyFactory__sset_instance(v int64) int64 {
	AndroidAPI9KeyFactory__clinit()
	AndroidAPI9KeyFactory__sv_instance = v
	return v
	return 0
}
func AndroidAPI9KeyFactory__clinit() int64 {
	if (AndroidAPI9KeyFactory__sinit != 0) {
		return 0
	}
	AndroidAPI9KeyFactory__sinit = 1
	AndroidKeyFactory__clinit()
	AndroidAPI9KeyFactory__sv_instance = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
	return 0
	return 0
}
func AndroidAPI9KeyFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func AndroidAPI9KeyFactory__s_getInstance_0() int64 {
	AndroidAPI9KeyFactory__clinit()
	if jt(jb((AndroidAPI9KeyFactory__sget_instance() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())))) {
		AndroidAPI9KeyFactory__sset_instance(AndroidAPI9KeyFactory__new_0())
		if (jexc != 0) {
			return 0
		}
	}
	return AndroidAPI9KeyFactory__sget_instance()
	return 0
	return 0
}
func AndroidAPI9KeyFactory__init_0(this int64) int64 {
	AndroidKeyFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AndroidAPI9KeyFactory__initFields(this)
	AndroidAPI9KeyFactory__uset_KEYCODE_BUTTON_L1(this, AndroidGameKey__new_2(KeyEvent__sget_KEYCODE_BUTTON_L1(), jr_literal(&jls_636fd5476c5a, "BUTTON L1")))
	if (jexc != 0) {
		return 0
	}
	AndroidAPI9KeyFactory__uset_KEYCODE_BUTTON_R1(this, AndroidGameKey__new_2(KeyEvent__sget_KEYCODE_BUTTON_R1(), jr_literal(&jls_3e823b449d58, "BUTTON R1")))
	if (jexc != 0) {
		return 0
	}
	AndroidAPI9KeyFactory__uset_KEYCODE_BUTTON_THUMBR(this, AndroidGameKey__new_2(KeyEvent__sget_KEYCODE_BUTTON_THUMBR(), jr_literal(&jls_d679280c62ae, "BUTTON THUMBR")))
	if (jexc != 0) {
		return 0
	}
	AndroidAPI9KeyFactory__uset_KEYCODE_BUTTON_THUMBL(this, AndroidGameKey__new_2(KeyEvent__sget_KEYCODE_BUTTON_THUMBL(), jr_literal(&jls_109f8db4c9f6, "BUTTON THUMBL")))
	if (jexc != 0) {
		return 0
	}
	AndroidAPI9KeyFactory__uset_KEYCODE_BUTTON_START(this, AndroidGameKey__new_2(KeyEvent__sget_KEYCODE_BUTTON_START(), jr_literal(&jls_9d3d210f7ec5, "BUTTON START")))
	if (jexc != 0) {
		return 0
	}
	AndroidAPI9KeyFactory__uset_KEYCODE_BUTTON_MODE(this, AndroidGameKey__new_2(KeyEvent__sget_KEYCODE_BUTTON_MODE(), jr_literal(&jls_c4a5fd5317af, "BUTTON MODE")))
	if (jexc != 0) {
		return 0
	}
	AndroidAPI9KeyFactory__uset_KEYCODE_BUTTON_B(this, AndroidGameKey__new_2(KeyEvent__sget_KEYCODE_BUTTON_B(), jr_literal(&jls_817a6c6789ad, "BUTTON B")))
	if (jexc != 0) {
		return 0
	}
	AndroidAPI9KeyFactory__uset_KEYCODE_BUTTON_A(this, AndroidGameKey__new_2(KeyEvent__sget_KEYCODE_BUTTON_A(), jr_literal(&jls_926d321f3f84, "BUTTON A")))
	if (jexc != 0) {
		return 0
	}
	AndroidAPI9KeyFactory__uset_KEYCODE_BUTTON_X(this, AndroidGameKey__new_2(KeyEvent__sget_KEYCODE_BUTTON_X(), jr_literal(&jls_b1da2d6466af, "BUTTON X")))
	if (jexc != 0) {
		return 0
	}
	AndroidAPI9KeyFactory__uset_KEYCODE_BUTTON_Y(this, AndroidGameKey__new_2(KeyEvent__sget_KEYCODE_BUTTON_Y(), jr_literal(&jls_4381eab19d2c, "BUTTON Y")))
	if (jexc != 0) {
		return 0
	}
	AndroidAPI9KeyFactory__uset_KEYCODE_BUTTON_L2(this, AndroidGameKey__new_2(KeyEvent__sget_KEYCODE_BUTTON_L2(), jr_literal(&jls_6785624fda17, "BUTTON L2")))
	if (jexc != 0) {
		return 0
	}
	AndroidAPI9KeyFactory__uset_KEYCODE_BUTTON_R2(this, AndroidGameKey__new_2(KeyEvent__sget_KEYCODE_BUTTON_R2(), jr_literal(&jls_df54a678669e, "BUTTON R2")))
	if (jexc != 0) {
		return 0
	}
	AndroidAPI9KeyFactory__uset_KEYCODE_BUTTON_SELECT(this, AndroidGameKey__new_2(KeyEvent__sget_KEYCODE_BUTTON_SELECT(), jr_literal(&jls_79dcc8990a46, "BUTTON SELECT")))
	if (jexc != 0) {
		return 0
	}
	AndroidAPI9KeyFactory__uset_KEYCODE_BUTTON_C(this, AndroidGameKey__new_2(KeyEvent__sget_KEYCODE_BUTTON_C(), jr_literal(&jls_096d27359e2d, "BUTTON C")))
	if (jexc != 0) {
		return 0
	}
	AndroidAPI9KeyFactory__uset_KEYCODE_BUTTON_Z(this, AndroidGameKey__new_2(KeyEvent__sget_KEYCODE_BUTTON_Z(), jr_literal(&jls_8c29b0954f12, "BUTTON Z")))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AndroidAPI9KeyFactory__new_0() int64 {
	AndroidAPI9KeyFactory__clinit()
	var this int64 = jnew(jcid_AndroidAPI9KeyFactory, jsize_AndroidAPI9KeyFactory)
	_ = this
	AndroidAPI9KeyFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_636fd5476c5a int64 = 0
var jls_3e823b449d58 int64 = 0
var jls_d679280c62ae int64 = 0
var jls_109f8db4c9f6 int64 = 0
var jls_9d3d210f7ec5 int64 = 0
var jls_c4a5fd5317af int64 = 0
var jls_817a6c6789ad int64 = 0
var jls_926d321f3f84 int64 = 0
var jls_b1da2d6466af int64 = 0
var jls_4381eab19d2c int64 = 0
var jls_6785624fda17 int64 = 0
var jls_df54a678669e int64 = 0
var jls_79dcc8990a46 int64 = 0
var jls_096d27359e2d int64 = 0
var jls_8c29b0954f12 int64 = 0

