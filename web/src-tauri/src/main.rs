// Mencegah jendela konsol tambahan pada build rilis Windows.
#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]

fn main() {
    eventin_checkin_lib::run()
}
