// Mock data of users that can be messaged
export const mockUsers = [
  {
    id: "user1",
    username: "sarah_lee",
    name: "Sarah Lee",
    profile_image_url: "https://images.unsplash.com/photo-1494790108377-be9c29b29330?q=80&w=100&auto=format&fit=crop",
    bio: "Digital artist and UX designer | Coffee enthusiast"
  },
  {
    id: "user2",
    username: "james_wilson",
    name: "James Wilson",
    profile_image_url: "https://images.unsplash.com/photo-1507003211169-0a1dd7228f2d?q=80&w=100&auto=format&fit=crop",
    bio: "Software Engineer | Dad of 2 | Runner"
  },
  {
    id: "user3",
    username: "emily_zhang",
    name: "Emily Zhang",
    profile_image_url: "https://images.unsplash.com/photo-1573496359142-b8d87734a5a2?q=80&w=100&auto=format&fit=crop",
    bio: "Product Manager | Travel photographer | Food lover"
  },
  {
    id: "user4",
    username: "mike_roberts",
    name: "Mike Roberts",
    profile_image_url: "https://images.unsplash.com/photo-1500648767791-00dcc994a43e?q=80&w=100&auto=format&fit=crop", 
    bio: "Marketing specialist | Tech enthusiast | Gamer"
  },
  {
    id: "user5",
    username: "alex_johnson",
    name: "Alex Johnson", 
    profile_image_url: "https://images.unsplash.com/photo-1539571696357-5a69c17a67c6?q=80&w=100&auto=format&fit=crop",
    bio: "UI Designer | Musician | Cat person"
  },
  {
    id: "user6",
    username: "taylor_brown",
    name: "Taylor Brown",
    profile_image_url: "https://images.unsplash.com/photo-1534528741775-53994a69daeb?q=80&w=100&auto=format&fit=crop", 
    bio: "Data scientist | Hiking enthusiast | Bookworm"
  },
  {
    id: "user7",
    username: "jordan_smith",
    name: "Jordan Smith",
    profile_image_url: "https://images.unsplash.com/photo-1521119989659-a83eee488004?q=80&w=100&auto=format&fit=crop",
    bio: "Startup founder | Mentor | Coffee addict"
  },
  {
    id: "user8",
    username: "riley_garcia",
    name: "Riley Garcia",
    profile_image_url: "https://images.unsplash.com/photo-1517841905240-472988babdf9?q=80&w=100&auto=format&fit=crop",
    bio: "Freelance writer | Yoga instructor | Plant parent"
  }
];

// Function to search users
export function searchUsers(query: string) {
  if (!query) return mockUsers;
  
  const lowerQuery = query.toLowerCase();
  return mockUsers.filter(user => 
    user.name.toLowerCase().includes(lowerQuery) || 
    user.username.toLowerCase().includes(lowerQuery)
  );
}