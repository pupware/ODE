const std = @import("std");
const client = @import("client.zig");

const ip: []const u8 = "0.0.0.0";
const port: u16 = 6688;

pub fn main(init: std.process.Init) !void {
    client.connect(init.io, ip, port) catch {
        return;
    };
}
