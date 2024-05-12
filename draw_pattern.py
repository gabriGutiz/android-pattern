
from PIL import Image, ImageDraw


def init_image(dim: int = 3) -> tuple[Image, dict]:
    dimension = 600
    border = 50
    radius = 10

    img = Image.new('RGBA', (dimension, dimension), (255, 255, 255, 255)) 
    draw = ImageDraw.Draw(img) 

    x = y = border + radius
    space_between_dots = int((dimension - 2*border - 2*radius*dim) / (dim - 1)) + 20
    points = {}
    for i in range(dim):
        for j in range(1, dim+1):
            points[i* dim + j] = (x, y)
            draw.ellipse((x-radius, y-radius, x+radius, y+radius), fill='black', outline='black')

            x += space_between_dots 
        x = border + radius
        y += space_between_dots

    return (img, points)


def draw_line(img: Image, x0: int, y0: int, x1: int, y1: int) -> Image:
    draw = ImageDraw.Draw(img) 
    draw.line((x0,y0, x1,y1), fill=(0,0,0), width=10)
    return img


def draw_pattern(pattern: list[int], dim: int = 3) -> Image:
    (img, points) = init_image()

    for position in range(len(pattern) - 1):
        x0, y0 = points.get(pattern[position])
        x1, y1 = points.get(pattern[position + 1])

        img = draw_line(img, x0, y0, x1, y1)

    return img


if __name__ == '__main__':
    pattern = [1, 2, 3]
    i = draw_pattern(pattern)
    i.show()

