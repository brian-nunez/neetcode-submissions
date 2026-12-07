class Observer {
    /**
     * @param {string} itemName
     */
    notify(itemName: string): void {
        throw new Error("Method 'notify()' must be implemented.");
    }
}

class Customer extends Observer {
    private name: string;
    private notifications: number;

    /**
     * @param {string} name
     */
    constructor(name: string) {
        super();
        this.name = name;
        this.notifications = 0;
    }

    /**
     * @param {string} itemName
     */
    notify(itemName: string): void {
        this.notifications += 1;
    }

    /**
     * @return {number}
     */
    countNotifications(): number {
        return this.notifications;
    }
}

class OnlineStoreItem {
    private itemName: string;
    private stock: number;
    private observers: Observer[];

    /**
     * @param {string} itemName
     * @param {number} stock
     */
    constructor(itemName: string, stock: number) {
        this.itemName = itemName;
        this.stock = stock;
        this.observers = [];
    }

    /**
     * @param {Observer} observer
     */
    subscribe(observer: Observer): number {
        this.observers.push(observer);

        return this.observers.length;
    }

    /**
     * @param {Observer} observer
     */
    unsubscribe(observer: Observer): void {
        this.observers = this.observers.filter(o => o != observer);
    }

    /**
     * @param {number} newStock
     */
    updateStock(newStock: number): void {
        const shouldNotify = newStock > 0 && this.stock == 0
        this.stock = newStock;
        if (shouldNotify) {
            this.observers.forEach(o => o.notify(this.itemName))
        }
    }
}
