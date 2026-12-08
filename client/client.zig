const std = @import("std");
const protocol = @import("protocol.zig");

pub fn connect(io: std.Io, ip: []const u8, port: u16) !void {
    const addr = try std.Io.net.IpAddress.parse(ip, port);
    var socket = try addr.connect(io, .{ .mode = .stream, .protocol = .tcp });
    defer socket.close(io);

    var readerBuffer: [4096]u8 = undefined;
    var reader = socket.reader(io, &readerBuffer);

    while (true) {
        const msg = try protocol.read(&reader.interface, &readerBuffer);
        if (std.mem.eql(u8, msg, "exit")) {
            return;
        }
    }
}
