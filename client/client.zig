const std = @import("std");

pub fn connect(io: std.Io, ip: []const u8, port: u16) !void {
    const addr = try std.Io.net.IpAddress.parse(ip, port);
    var socket = try addr.connect(io, .{ .mode = .stream, .protocol = .tcp });
    defer socket.close();
}
