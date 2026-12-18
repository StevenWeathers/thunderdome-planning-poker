/** how a contact value of each type that can be followed is linked */
export const contactLinks: Record<string, (value: string) => string> = {
  email: value => `mailto:${value}`,
  phone: value => `tel:${value.split(/x|ext/i)[0].replace(/[^0-9+]/g, '')}`,
  link: value => value,
};
