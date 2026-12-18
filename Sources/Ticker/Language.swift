import Foundation
import Observation

enum AppLanguage: String, Sendable {
    case system, english = "en", chinese = "zh-Hans"

    func resolve(_ preferred: [String]) -> AppLanguage {
        guard self == .system else { return self }
        guard let first = preferred.first else { return .english }
        return Locale(identifier: first).language.languageCode?.identifier == "zh" ? .chinese : .english
    }

    func text(_ english: String, _ chinese: String) -> String {
        self == .chinese ? chinese : english
    }
}

// AppKit, SwiftUI and background request errors share one preference.
// UserDefaults and ObservationRegistrar both support concurrent reads.
final class LanguageSettings: Observable, Sendable {
    static let shared = LanguageSettings()
    private let registrar = ObservationRegistrar()
    private let key: String

    init(key: String = "tickerLanguage") {
        self.key = key
    }

    var preference: AppLanguage {
        get {
            registrar.access(self, keyPath: \.preference)
            return UserDefaults.standard.string(forKey: key).flatMap(AppLanguage.init(rawValue:)) ?? .system
        }
        set {
            registrar.withMutation(of: self, keyPath: \.preference) {
                UserDefaults.standard.set(newValue.rawValue, forKey: key)
            }
        }
    }

    var resolved: AppLanguage { preference.resolve(Locale.preferredLanguages) }
    var locale: Locale { Locale(identifier: resolved.rawValue) }

    func systemDidChange() {
        if preference == .system { registrar.withMutation(of: self, keyPath: \.preference) {} }
    }
}

func tr(_ english: String, _ chinese: String) -> String {
    LanguageSettings.shared.resolved.text(english, chinese)
}
