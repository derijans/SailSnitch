#pragma once

#include "rule.h"
#include "rulematch.h"

#include <QObject>

#include <optional>

class RuleListModel;

class RuleEditor : public QObject
{
    Q_OBJECT
    Q_PROPERTY(QString name READ name NOTIFY loaded)
    Q_PROPERTY(QString appIdentity READ appIdentity NOTIFY loaded)
    Q_PROPERTY(QString appState READ appState NOTIFY loaded)
    Q_PROPERTY(bool matchEditable READ matchEditable NOTIFY loaded)
    Q_PROPERTY(QString operatorSummary READ operatorSummary NOTIFY loaded)
    Q_PROPERTY(QString description MEMBER m_description NOTIFY edited)
    Q_PROPERTY(QString action MEMBER m_action NOTIFY edited)
    Q_PROPERTY(QString duration MEMBER m_duration NOTIFY edited)
    Q_PROPERTY(bool enabled MEMBER m_enabled NOTIFY edited)
    Q_PROPERTY(bool precedence MEMBER m_precedence NOTIFY edited)
    Q_PROPERTY(bool nolog MEMBER m_nolog NOTIFY edited)
    Q_PROPERTY(QString host MEMBER m_host NOTIFY edited)
    Q_PROPERTY(QString address MEMBER m_address NOTIFY edited)
    Q_PROPERTY(QString port MEMBER m_port NOTIFY edited)
    Q_PROPERTY(QString protocol MEMBER m_protocol NOTIFY edited)
    Q_PROPERTY(QString problem READ problem NOTIFY edited)

public:
    explicit RuleEditor(const RuleListModel &rules, QObject *parent = nullptr);

    [[nodiscard]] QString name() const;
    [[nodiscard]] QString appIdentity() const;
    [[nodiscard]] QString appState() const;
    [[nodiscard]] bool matchEditable() const;
    [[nodiscard]] QString operatorSummary() const;
    [[nodiscard]] QString problem() const;

    Q_INVOKABLE bool load(const QString &name);
    Q_INVOKABLE void save();
    Q_INVOKABLE void remove();

signals:
    void loaded();
    void edited();
    void saveRequested(const QString &ruleJson);
    void deleteRequested(const QString &name);

private:
    void loadEditableFields();
    [[nodiscard]] RuleMatch editedMatch() const;
    [[nodiscard]] Rule editedRule() const;

    const RuleListModel *m_rules;
    Rule m_rule;
    std::optional<RuleMatch> m_loadedMatch;
    QString m_description;
    QString m_action;
    QString m_duration;
    bool m_enabled = false;
    bool m_precedence = false;
    bool m_nolog = false;
    QString m_host;
    QString m_address;
    QString m_port;
    QString m_protocol;
};
