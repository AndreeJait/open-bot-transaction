const icon = (d: string) => function Icon() {
  return <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.9" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d={d} /></svg>;
};
export const HomeIcon = icon("M3 7h18v10H3zM12 14.500a2.500 2.500 0 1 0 0-5 2.500 2.500 0 0 0 0 5M6 10v4M18 10v4");
export const ListIcon = icon("M4 6h16M4 12h16M4 18h10");
export const SlipIcon = icon("M6 3h12v18l-3-2-3 2-3-2-3 2zM9 8h6M9 12h6");
export const GoalIcon = icon("M5 21V4M5 5h13l-3 4 3 4H5");
export const UserIcon = icon("M12 12a4 4 0 1 0 0-8 4 4 0 0 0 0 8M4.500 20c1-3.500 4-5 7.500-5s6.500 1.500 7.500 5");
export const PeopleIcon = icon("M9 11.500a3.500 3.500 0 1 0 0-7 3.500 3.500 0 0 0 0 7M2.500 19.500c.8-3 3.300-4.500 6.500-4.500s5.700 1.500 6.500 4.500M16 4.800a3.500 3.500 0 0 1 0 6.400M18.500 15.400c1.600.7 2.600 2.100 3 4.100");
export const BooksIcon = icon("M5 4h10a3 3 0 0 1 3 3v13H8a3 3 0 0 1-3-3zM5 17a3 3 0 0 1 3-3h10M9 8h5");
export const ChatIcon = icon("M4 5h16v11H11l-5 4v-4H4zM8.500 10.500h.01M12 10.500h.01M15.500 10.500h.01");
export const PlusIcon = icon("M12 5v14M5 12h14");
export const InIcon = icon("M12 4v14M6 12l6 6 6-6");
export const OutIcon = icon("M12 20V6M6 12l6-6 6 6");
export const SwapIcon = icon("M8 9l4-4 4 4M8 15l4 4 4-4");
export const DownIcon = icon("M7 10l5 5 5-5");
export const CheckIcon = icon("M5 12.500l4.500 4.500L19 7.500");
