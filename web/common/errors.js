var API_ERROR_MESSAGES = {
  // create / generate
  'dto contains one or more missing fields':                                       'Preencha todos os campos obrigatórios.',
  'dto contains errors: invalid game type':                                        'Tipo de jogo inválido.',
  'dto contains errors: number of games should be greater than zero':              'A quantidade de jogos deve ser maior que zero.',
  'dto contains errors: amount of picked numbers should be within a valid range':  'A quantidade de números por jogo está fora do intervalo permitido para este tipo de jogo.',
  'dto contains errors: amount of fixed numbers cannot be greater than picked numbers': 'A quantidade de números fixos não pode ser maior que a quantidade de números por jogo.',
  'dto contains errors: amount of most sorted numbers cannot be greater than remaining numbers': 'A quantidade de números mais sorteados não pode ser maior que os números restantes.',
  'dto contains errors: a fixed number cannot be a most sorted at same time or vice-versa': 'Um número não pode ser fixo e mais sorteado ao mesmo tempo.',
  'dto contains errors: some fixed numbers are invalid -- choose numbers within a valid range': 'Alguns números fixos estão fora do intervalo válido para este tipo de jogo.',
  'dto contains errors: some most sorted numbers are invalid -- choose numbers within a valid range': 'Alguns números mais sorteados estão fora do intervalo válido para este tipo de jogo.',
  'dto contains errors: number of games is invalid -- not enough distinct games exist with the given fixed and excluded numbers': 'Quantidade de jogos inválida: não existem jogos distintos suficientes com os números fixos e excluídos informados.',
  'dto contains errors: number of games cannot be greater than 10000': 'A quantidade de jogos não pode ser maior que 10000.',
  'dto contains errors: some favored numbers are invalid -- choose numbers within a valid range': 'Alguns números favoritos estão fora do intervalo válido para este tipo de jogo.',
  'dto contains errors: some disfavored numbers are invalid -- choose numbers within a valid range': 'Alguns números desfavorecidos estão fora do intervalo válido para este tipo de jogo.',
  'dto contains errors: some excluded numbers are invalid -- choose numbers within a valid range': 'Alguns números excluídos estão fora do intervalo válido para este tipo de jogo.',
  'dto contains errors: too many excluded numbers -- not enough numbers left to fill a game': 'Números excluídos demais: não sobram números suficientes para completar um jogo.',
  'could not find enough distinct games -- reduce the number of games or relax the fixed/excluded numbers': 'Não foi possível encontrar jogos distintos suficientes. Reduza a quantidade de jogos ou ajuste os números fixos/excluídos.',
  // conflict
  'combination already exists':          'Esta combinação já foi gerada anteriormente.',
  'combination generated already':       'Esta combinação já foi gerada anteriormente.',
  // not found
  'combination does not exist':          'Combinação não encontrada.',
  'no combination registered with this id': 'Combinação não encontrada.',
  // list
  'no such game type registered':        'Tipo de jogo inválido.',
  // import
  'invalid multipart form':              'Erro ao processar o arquivo enviado.',
  'invalid or missing game_type':        'Tipo de jogo inválido ou não informado.',
  'missing file field':                  'Nenhum arquivo foi enviado.',
  // generate-from
  'invalid json body':                   'Dados inválidos enviados ao servidor.',
  'existing_games contains invalid games': 'Os jogos importados contêm jogos inválidos.',
  'carry_games contains invalid games':    'Os jogos gerados anteriormente contêm jogos inválidos.',
  // server
  'internal server error':               'Erro interno do servidor. Tente novamente.'
};

var LIST_NAMES = {
  'fixed': 'fixos',
  'excluded': 'excluídos',
  'favored': 'favoritos',
  'disfavored': 'desfavorecidos'
};

// Messages that embed a number or list name cannot be matched exactly.
var API_ERROR_PATTERNS = [
  [/^dto contains errors: number (\d+) appears more than once in (\w+)$/, function (m) {
    return 'O número ' + m[1] + ' aparece mais de uma vez nos números ' + LIST_NAMES[m[2]] + '.';
  }],
  [/^dto contains errors: number (\d+) appears in both (\w+) and (\w+)$/, function (m) {
    return 'O número ' + m[1] + ' não pode estar ao mesmo tempo nos números ' + LIST_NAMES[m[2]] + ' e ' + LIST_NAMES[m[3]] + '.';
  }]
];

function friendlyError(xhr, fallback) {
  var raw = '';
  try {
    var parsed = JSON.parse(xhr.responseText);
    raw = (parsed.message || xhr.responseText || '').trim().toLowerCase();
  } catch (e) {
    raw = (xhr.responseText || '').trim().toLowerCase();
  }
  if (API_ERROR_MESSAGES[raw]) return API_ERROR_MESSAGES[raw];
  for (var i = 0; i < API_ERROR_PATTERNS.length; i++) {
    var m = raw.match(API_ERROR_PATTERNS[i][0]);
    if (m) return API_ERROR_PATTERNS[i][1](m);
  }
  return fallback || 'Erro inesperado. Tente novamente.';
}
