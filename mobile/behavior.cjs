exports.nextAction = function (
  action,
  { quiet, friend },
  random = Math.random,
) {
  let next = 0;
  if (action === 15) next = 2;
  else if (action === 2) next = 6;
  else if (action === 0 || action === 10) {
    if (quiet) next = action === 0 ? 10 : 0;
    else if (random() < friend.Sleepiness / 300) next = 15;
    else {
      const pool =
        random() < friend.Curiosity / 100
          ? [1, 4, 8, 9, 13, 14]
          : [5, 7, 10, 11];
      next = pool[Math.floor(random() * pool.length)];
    }
  }
  return next;
};
