# Decisions and trade-offs

The deliberate choices InkDomino rests on: what was chosen, over what and what it costs. The detail is in
[ARCHITECTURE.md](ARCHITECTURE.md). What every reMarkablePro app shares is recorded once, in
reMarkablePro-common's
[DECISIONS-TRADEOFFS.md](https://github.com/oernster/reMarkablePro-common/blob/main/DECISIONS-TRADEOFFS.md).

## What it is and is not

**Everybody sits at one tablet.** Playing somebody elsewhere would need a network, accounts and a server. The app stays private
and simple; a friend in another town cannot join and the tablet has to be handed round.

**Five games with one kind of set.** They cover plain matching, drawing, scoring in play and playing in teams. Games with branching trains or
larger sets need another table and are left out.

**No sound, no shuffle to watch, no sliding tile.** The panel is slow to change, so a tile in motion would be a smear. A tile is
tapped and its place is tapped; it then lies there.

## The rules

**A game follows one source as a whole.** Taking the best of several pages would make a game nobody plays. Whoever grew up with other
rules will miss theirs; the page of rules says whose they are.

**Only the target can be changed.** Hands, reserves and passes belong together and cannot be chosen one by one. A house rule cannot be had.

**Where the source is silent the app decides and says so.** The gap has to be closed somehow. A reader sees which rules are the app's own.

**The app counts every score itself.** Nobody can overlook a score or claim one that was missed. Those who like that part of the
game lose it.

## Hidden hands

**The hand is covered between people, always.** It costs a tap each turn. A match of two people without a curtain would not be dominoes.

**The hand is covered after a minute alone.** A long think can find its tiles covered. A tablet left on the table does not show them to the room.

**What the panel may keep is said, not solved.** Whether a trace of a hand can be read after it is covered was not measured. The app says so
where a match is set up instead of promising what nobody tested.

**A match can be worked out from its file.** It keeps one number in place of every hand, which makes a deal safe against being had again.
Someone who opens the tablet's files can cheat.

**Computers know what a player may know.** That is held by the shape of the program and by tests rather than by good intentions. The computer cannot be
made stronger by letting it peek.

## Playing

**A tile is shown in its place before it is played.** The panel answers late and a wrong tile costs a deal. It asks for more taps a turn.

**Nothing can be taken back once a tile was drawn or a hand laid open.** What was seen cannot be unseen. A slip before a draw stands.

**Taking back needs a yes from everybody.** The tablet cannot tell who tapped. It rests on the good faith of the table.

**While trying a move the player chooses the replies.** The app proposes no tile for anyone, since a proposal could be read as a hint. Trying is
slower than being shown.

**A clock stands while a hand is covered.** Handing the tablet over is nobody's thinking time. Players in a hurry can choose the other way.

**A lost time ends the match for the whole table.** Playing on with a seat missing would need rules no source gives. With three or four players the highest
score of the others wins.

## The computer

**Its own players, not an engine from outside.** The app stays one binary with nothing to license or to fetch. They play well and not perfectly.

**Levels differ in what they weigh.** Beginner weighs nothing, Intermediate its own hand, Advanced what the others may hold. The steps between them
are uneven: in Block, where luck of the deal rules, the best has little to win.

**Strength is measured between the levels alone.** Each was held against the one below it on a computer. How any of them does against people is not
known, so matches with them change no rating.

**Every answer takes at least a second.** An instant answer would tell the table that there was only one to give. A match against computers is a little slower for it.

## Players and results

**Everything is worked out from the matches kept.** A rating cannot disagree with the matches behind it. A finished
match therefore stays, as does a player: the app offers no way to delete either.

**Only two named people can play a rated match.** No fair way was settled to rate three players or a team. Their matches count in the figures alone.

**The rating is local and says so.** It uses a well known formula on the matches of one tablet. It cannot be compared with a rating
from anywhere else.

**Names are written by hand first.** The pen is why people own this tablet. A name in handwriting cannot be put in a sentence,
so such a player is called by the number of their seat there.

## Looks

**Tiles that look like objects, beside two sets that are plain.** Ivory and walnut please the eye. The panel shows deep shades less
clearly than pure ones, so there is a look in black and white with a colour for each number and one in yellow and blue.

**The yellow tiles lie on white alone.** Their black borders would sink into felt or wood. The choice of a table goes away with it.

**The pips are drawn by the app, never part of a picture.** A picture with the wrong number of pips would be a wrong tile. Light and shade on them are simpler
for it.

**All tiles of a hand are in sight at once.** Nothing scrolls. The largest hands have small tiles, though none smaller than a finger needs.

**A long line becomes smaller.** The table does not move under it. A long line with four arms is harder to read than a short one; its tiles are
smaller than those of the hand, yet nobody has to tap them.

## Left for later

**Analysis, positions, puzzles, copies out and more games are not in it.** Each is written down in the requirements. The
app was wanted whole for five games first; a player who wants to study a match has to wait.
