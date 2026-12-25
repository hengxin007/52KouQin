#pragma once
#include <cmath>
#include <cstdint>
#include <cstdio>
#include <map>
#include <stdexcept>
#include <string>
#include <utility>
#include <variant>
#include <vector>

namespace kq {

struct JsonValue {
    using Array = std::vector<JsonValue>;
    using Object = std::vector<std::pair<std::string, JsonValue>>; // preserves insertion order
    std::variant<std::nullptr_t, bool, double, std::string, Array, Object> v = nullptr;

    JsonValue() = default;
    JsonValue(std::nullptr_t) : v(nullptr) {}
    JsonValue(bool b) : v(b) {}
    JsonValue(int n) : v(static_cast<double>(n)) {}
    JsonValue(double d) : v(d) {}
    JsonValue(const char* s) : v(std::string(s ? s : "")) {}
    JsonValue(std::string s) : v(std::move(s)) {}
    JsonValue(Array a) : v(std::move(a)) {}
    JsonValue(Object o) : v(std::move(o)) {}

    bool isNull() const { return std::holds_alternative<std::nullptr_t>(v); }
    bool isBool() const { return std::holds_alternative<bool>(v); }
    bool isNumber() const { return std::holds_alternative<double>(v); }
    bool isString() const { return std::holds_alternative<std::string>(v); }
    bool isArray() const { return std::holds_alternative<Array>(v); }
    bool isObject() const { return std::holds_alternative<Object>(v); }

    bool asBool(bool def = false) const { return isBool() ? std::get<bool>(v) : def; }
    double asDouble(double def = 0.0) const { return isNumber() ? std::get<double>(v) : def; }
    int asInt(int def = 0) const { return isNumber() ? static_cast<int>(std::llround(std::get<double>(v))) : def; }
    std::string asString(const std::string& def = {}) const { return isString() ? std::get<std::string>(v) : def; }
    const Array& asArray() const { return std::get<Array>(v); }
    Array& asArray() { return std::get<Array>(v); }
    const Object& asObject() const { return std::get<Object>(v); }
    Object& asObject() { return std::get<Object>(v); }

    const JsonValue* get(const std::string& key) const {
        if (!isObject()) return nullptr;
        for (const auto& kv : std::get<Object>(v)) {
            if (kv.first == key) return &kv.second;
        }
        return nullptr;
    }

    JsonValue& set(const std::string& key, JsonValue val) {
        if (!isObject()) v = Object{};
        auto& obj = std::get<Object>(v);
        for (auto& kv : obj) {
            if (kv.first == key) { kv.second = std::move(val); return kv.second; }
        }
        obj.emplace_back(key, std::move(val));
        return obj.back().second;
    }

    static JsonValue makeObject() { return JsonValue(Object{}); }
    static JsonValue makeArray() { return JsonValue(Array{}); }
};

class JsonParser {
public:
    explicit JsonParser(const std::string& src) : s_(src) {}

    JsonValue parse() {
        skipWs();
        JsonValue val = parseValue();
        skipWs();
        if (pos_ != s_.size()) throw std::runtime_error("JSON 尾部存在多余字符");
        return val;
    }

private:
    const std::string& s_;
    size_t pos_ = 0;

    void skipWs() {
        while (pos_ < s_.size() && (s_[pos_] == ' ' || s_[pos_] == '\t' || s_[pos_] == '\r' || s_[pos_] == '\n')) pos_++;
    }
    char peek() const { return pos_ < s_.size() ? s_[pos_] : '\0'; }
    char next() { return pos_ < s_.size() ? s_[pos_++] : '\0'; }

    JsonValue parseValue() {
        skipWs();
        char c = peek();
        if (c == '"') return JsonValue(parseString());
        if (c == '{') return parseObject();
        if (c == '[') return parseArray();
        if (c == 't') { expect("true"); return JsonValue(true); }
        if (c == 'f') { expect("false"); return JsonValue(false); }
        if (c == 'n') { expect("null"); return JsonValue(nullptr); }
        if (c == '-' || (c >= '0' && c <= '9')) return parseNumber();
        throw std::runtime_error("JSON 语法错误");
    }

    void expect(const char* lit) {
        for (const char* p = lit; *p; ++p) {
            if (next() != *p) throw std::runtime_error("JSON 关键字无效");
        }
    }

    static void appendUtf8(std::string& out, uint32_t cp) {
        if (cp <= 0x7F) {
            out.push_back((char)cp);
        } else if (cp <= 0x7FF) {
            out.push_back((char)(0xC0 | (cp >> 6)));
            out.push_back((char)(0x80 | (cp & 0x3F)));
        } else if (cp <= 0xFFFF) {
            out.push_back((char)(0xE0 | (cp >> 12)));
            out.push_back((char)(0x80 | ((cp >> 6) & 0x3F)));
            out.push_back((char)(0x80 | (cp & 0x3F)));
        } else {
            out.push_back((char)(0xF0 | (cp >> 18)));
            out.push_back((char)(0x80 | ((cp >> 12) & 0x3F)));
            out.push_back((char)(0x80 | ((cp >> 6) & 0x3F)));
            out.push_back((char)(0x80 | (cp & 0x3F)));
        }
    }

    uint16_t parseHex4() {
        uint16_t val = 0;
        for (int i = 0; i < 4; ++i) {
            char c = next();
            val <<= 4;
            if (c >= '0' && c <= '9') val |= (uint16_t)(c - '0');
            else if (c >= 'a' && c <= 'f') val |= (uint16_t)(10 + c - 'a');
            else if (c >= 'A' && c <= 'F') val |= (uint16_t)(10 + c - 'A');
            else throw std::runtime_error("JSON \\u 转义非法");
        }
        return val;
    }

    std::string parseString() {
        if (next() != '"') throw std::runtime_error("JSON 缺少引号");
        std::string out;
        while (pos_ < s_.size()) {
            char c = next();
            if (c == '"') return out;
            if (c == '\\') {
                char e = next();
                switch (e) {
                    case '"': out.push_back('"'); break;
                    case '\\': out.push_back('\\'); break;
                    case '/': out.push_back('/'); break;
                    case 'b': out.push_back('\b'); break;
                    case 'f': out.push_back('\f'); break;
                    case 'n': out.push_back('\n'); break;
                    case 'r': out.push_back('\r'); break;
                    case 't': out.push_back('\t'); break;
                    case 'u': {
                        uint32_t cp = parseHex4();
                        if (cp >= 0xD800 && cp <= 0xDBFF && pos_ + 2 <= s_.size() && s_[pos_] == '\\' && s_[pos_ + 1] == 'u') {
                            pos_ += 2;
                            uint32_t lo = parseHex4();
                            if (lo >= 0xDC00 && lo <= 0xDFFF) {
                                cp = 0x10000 + (((cp - 0xD800) << 10) | (lo - 0xDC00));
                            }
                        }
                        appendUtf8(out, cp);
                        break;
                    }
                    default: throw std::runtime_error("JSON 未知转义字符");
                }
            } else {
                out.push_back(c);
            }
        }
        throw std::runtime_error("JSON 字符串未闭合");
    }

    JsonValue parseNumber() {
        size_t start = pos_;
        if (peek() == '-') pos_++;
        while (pos_ < s_.size() && s_[pos_] >= '0' && s_[pos_] <= '9') pos_++;
        if (peek() == '.') {
            pos_++;
            while (pos_ < s_.size() && s_[pos_] >= '0' && s_[pos_] <= '9') pos_++;
        }
        if (peek() == 'e' || peek() == 'E') {
            pos_++;
            if (peek() == '+' || peek() == '-') pos_++;
            while (pos_ < s_.size() && s_[pos_] >= '0' && s_[pos_] <= '9') pos_++;
        }
        double d = std::stod(s_.substr(start, pos_ - start));
        return JsonValue(d);
    }

    JsonValue parseArray() {
        next(); // '['
        JsonValue::Array arr;
        skipWs();
        if (peek() == ']') { next(); return JsonValue(std::move(arr)); }
        while (true) {
            arr.push_back(parseValue());
            skipWs();
            char c = next();
            if (c == ']') break;
            if (c != ',') throw std::runtime_error("JSON 数组缺少逗号");
        }
        return JsonValue(std::move(arr));
    }

    JsonValue parseObject() {
        next(); // '{'
        JsonValue::Object obj;
        skipWs();
        if (peek() == '}') { next(); return JsonValue(std::move(obj)); }
        while (true) {
            skipWs();
            std::string key = parseString();
            skipWs();
            if (next() != ':') throw std::runtime_error("JSON 对象缺少冒号");
            JsonValue val = parseValue();
            obj.emplace_back(std::move(key), std::move(val));
            skipWs();
            char c = next();
            if (c == '}') break;
            if (c != ',') throw std::runtime_error("JSON 对象缺少逗号");
        }
        return JsonValue(std::move(obj));
    }
};

inline JsonValue parseJson(const std::string& text) {
    return JsonParser(text).parse();
}

inline void escapeJsonString(const std::string& s, std::string& out) {
    out.push_back('"');
    for (unsigned char c : s) {
        switch (c) {
            case '"': out += "\\\""; break;
            case '\\': out += "\\\\"; break;
            case '\b': out += "\\b"; break;
            case '\f': out += "\\f"; break;
            case '\n': out += "\\n"; break;
            case '\r': out += "\\r"; break;
            case '\t': out += "\\t"; break;
            default:
                if (c < 0x20) {
                    char buf[8];
                    snprintf(buf, sizeof(buf), "\\u%04x", c);
                    out += buf;
                } else {
                    out.push_back((char)c);
                }
        }
    }
    out.push_back('"');
}

inline void dumpJsonImpl(const JsonValue& val, std::string& out, int indent, int depth) {
    if (val.isNull()) { out += "null"; return; }
    if (val.isBool()) { out += val.asBool() ? "true" : "false"; return; }
    if (val.isNumber()) {
        double d = val.asDouble();
        if (!std::isfinite(d)) { out += "0"; return; }
        if (std::fabs(d - std::llround(d)) < 1e-9 && std::fabs(d) < 1e15) {
            out += std::to_string(std::llround(d));
        } else {
            char buf[64];
            snprintf(buf, sizeof(buf), "%.6g", d);
            out += buf;
        }
        return;
    }
    if (val.isString()) { escapeJsonString(val.asString(), out); return; }
    if (val.isArray()) {
        const auto& a = val.asArray();
        if (a.empty()) { out += "[]"; return; }
        out += "[\n";
        for (size_t i = 0; i < a.size(); ++i) {
            out.append((depth + 1) * indent, ' ');
            dumpJsonImpl(a[i], out, indent, depth + 1);
            if (i + 1 < a.size()) out += ",";
            out += "\n";
        }
        out.append(depth * indent, ' ');
        out += "]";
        return;
    }
    if (val.isObject()) {
        const auto& o = val.asObject();
        if (o.empty()) { out += "{}"; return; }
        out += "{\n";
        for (size_t i = 0; i < o.size(); ++i) {
            out.append((depth + 1) * indent, ' ');
            escapeJsonString(o[i].first, out);
            out += ": ";
            dumpJsonImpl(o[i].second, out, indent, depth + 1);
            if (i + 1 < o.size()) out += ",";
            out += "\n";
        }
        out.append(depth * indent, ' ');
        out += "}";
    }
}

inline std::string dumpJson(const JsonValue& val, int indent = 2) {
    std::string out;
    out.reserve(512);
    dumpJsonImpl(val, out, indent, 0);
    out.push_back('\n');
    return out;
}

} // namespace kq
