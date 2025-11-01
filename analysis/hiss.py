import re
from imgcat import imgcat
COLS = 80

def clear_scroll_back():
	print("\033[H\033[2J\033]1337;ClearScrollback\007")

class Formatter:
    def __init__(self):
        self.colors = {
            "/": "\x1b[0m",
            "bold": "\x1b[1m",
            "underline": "\x1b[4m",

            "red": "\x1b[38;5;9m",
            "orange": "\x1b[38;5;214m",
            "coral": "\x1b[38;5;204m",
            "magenta": "\x1b[38;5;13m",
            "green": "\x1b[38;5;10m",
            "dark-green": "\x1b[38;5;28m",
            "yellow": "\x1b[38;5;11m",
            "light-yellow": "\x1b[38;5;228m",
            "cyan": "\x1b[38;5;14m",
            "gray": "\x1b[38;5;243m",
            "light-gray": "\x1b[38;5;246m",
            "blue": "\x1b[38;5;12m",
        }
        self.style_regex = re.compile("{{(" + '|'.join(self.colors.keys()) + ")}}")

    def f(self, format, *args):
        return self.fi(0, format, *args)

    def fi(self, indentation, format, *args):
        return self.fiw(indentation, 0, format, *args)

    def fiw(self, indentation, max_width, format, *args):
        styled = self.style(format % args)
        if indentation == 0 and max_width == 0:
            return styled

        last_char_is_newline = styled[len(styled) - 1] == "\n"
        lines = styled.splitlines()

        if max_width > 0:
            out = []
            max_width = max_width - indentation * 2
            for line in lines:
                if self.length(line) <= max_width:
                    out.append(line)
                    continue
                words = line.split(" ")
                out_words = [words[0]]
                length = self.length(words[0])
                for word in words[1:]:
                    word_length = self.length(word)
                    if length + word_length + 1 <= max_width:
                        length += word_length + 1
                        out_words.append(word)
                        continue
                    out.append(" ".join(out_words))
                    out_words = [word]
                    length = word_length
                if len(out_words) > 0:
                    out.append(" ".join(out_words))
            lines = out

        padding = "  " * indentation
        lines = [padding + line for line in lines]

        styled = "\n".join(lines)
        if last_char_is_newline:
            styled += "\n"
        return styled

    def banner(self, format, *args):
        s = self.f("{{bold}}" + format + "{{/}}", *args)
        s = s + "\n" + self.length(s) * "=" + "\n"
        return s

    def replace_color(self, match):
        key = match.group().strip("{}")
        if key in self.colors:
            return self.colors[key]
        return match.group()

    def style(self, s):
        return self.style_regex.sub(self.replace_color, s)

    def length(self, s):
        n = 0
        in_style = False
        for c in s:
            if in_style:
                if c == 'm':
                    in_style = False
                continue
            if c == '\x1b':
                in_style = True
                continue
            n += 1
        return n


singleton_formatter = Formatter()


def f(format, *args):
    return singleton_formatter.f(format, *args)


def fi(indentation, format, *args):
    return singleton_formatter.fi(indentation, format, *args)


def fiw(indentation, width, format, *args):
    return singleton_formatter.fiw(indentation, width, format, *args)


def banner(format, *args):
    return singleton_formatter.banner(format, *args)


def p(format, *args):
    print(f(format, *args), end='')


def pi(indentation, format, *args):
    print(fi(indentation, format, *args), end='')


def piw(indentation, width, format, *args):
    print(fiw(indentation, width, format, *args), end='')

def pln(format, *args):
    print(f(format+"\n", *args), end='')


def plni(indentation, format, *args):
    print(fi(indentation, format+"\n", *args), end='')


def plniw(indentation, width, format, *args):
    print(fiw(indentation, width, format+"\n", *args), end='')


def pbanner(format, *args):
    print(banner(format, *args), end='')

def show_image(path, height=None):
    imgcat(open(path), height=height)
