class Shape {
    /**
     * @return {Shape}
     */
    clone(): Shape {
        return new Shape();
    }


    getWidth(): number { return 0; }
    getHeight(): number { return 0; }
    getLength(): number { return 0; }
}

/**
 * @param {number} width
 * @param {number} height
 * @return {Rectangle}
 */
class Rectangle extends Shape {
    private width: number;
    private height: number;

    constructor(width, height) {
        super();
        this.width = width;
        this.height = height;
    }

    /**
     * @return {number}
     */
    getWidth(): number {
        return this.width;
    }

    /**
     * @return {number}
     */
    getHeight(): number {
        return this.height;
    }

    /**
     * @return {Shape}
     */
    clone(): Shape {
        return new Rectangle(this.width, this.height);
    }
}

/**
 * @param {number} length
 * @return {Square}
 */
class Square extends Shape {
    private length: number;

    constructor(length) {
        super();
        this.length = length;
    }

    /**
     * @return {number}
     */
    getLength(): number {
        return this.length;
    }

    /**
     * @return {Shape}
     */
    clone(): Shape {
        return new Square(this.length);
    }
}

class Test {
    /**
     * @param {Shape[]} shapes
     * @return {Shape[]}
     */
    cloneShapes(shapes: Shape[]): Shape[] {
        return shapes.map(s => s.clone());
    }
}
