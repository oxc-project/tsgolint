export class Planner {
  #batch = 1;
  get cost() {
    return this.#batch;
  }
}
