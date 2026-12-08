const std = @import("std");

pub const max = 4096;

pub fn write(writer: *std.Io.Writer, msg: []const u8) !void {
    if (msg.len > max) {
        return error.MessageTooLong;
    }

    try writer.writeInt(u32, @intCast(msg.len), .big);
    try writer.writeAll(msg);
    try writer.flush();
}

pub fn read(reader: *std.Io.Reader, buf: []u8) ![]u8 {
    const size = try reader.takeInt(u32, .big);

    if (size > max) {
        return error.MessageTooLong;
    }

    try reader.readSliceAll(buf[0..size]);
    return buf[0..size];
}
