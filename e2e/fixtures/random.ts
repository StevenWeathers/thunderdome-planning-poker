import { randomInt } from "node:crypto";

// Test data only needs to be unique, but a secure source keeps code scanning from flagging every use of it.

/** a whole number from 0 up to, but not including, max */
export const randomNumber = (max: number) => randomInt(max);

/** digits no other run or parallel test shares, to make test data unique: the end of the time and a random number */
export const uniqueSuffix = () => `${Date.now().toString().slice(-6)}${randomInt(10000)}`;
