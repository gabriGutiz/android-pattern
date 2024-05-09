
class PatternEndedException(Exception):
    message: str


    def __init__(self):
        self.message = 'Pattern ended'


class InvalidPositionException(Exception):
    message: str


    def __init__(self):
        self.message = 'Invalid Position'


class PatternException(Exception):
    message: str


    def __init__(self, message: str):
        self.message = message

